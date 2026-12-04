package services

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"

	"realtime-polling/models"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrInvalidVote  = errors.New("invalid vote")
	ErrAlreadyVoted = errors.New("you have already voted in this poll")
)

type VoteService struct {
	polls *mongo.Collection
	votes *mongo.Collection
	redis *redis.Client

	pollLocks sync.Map
}

func NewVoteService(
	polls *mongo.Collection,
	votes *mongo.Collection,
	redisClient *redis.Client,
) *VoteService {
	return &VoteService{
		polls: polls,
		votes: votes,
		redis: redisClient,
	}
}

func (s *VoteService) getPollLock(pollID string) *sync.Mutex {
	lock, _ := s.pollLocks.LoadOrStore(pollID, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

func (s *VoteService) CastVote(
	ctx context.Context,
	pollID string,
	userID bson.ObjectID,
	optionID string,
) (*models.Vote, error) {

	id, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		return nil, ErrPollNotFound
	}
	pollLock := s.getPollLock(pollID)
	pollLock.Lock()
	defer pollLock.Unlock()

	var poll models.Poll
	err = s.polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPollNotFound
		}
		return nil, err
	}

	if poll.Status != models.PollStatusActive ||
		(poll.ExpiresAt != nil && !poll.ExpiresAt.After(time.Now())) {
		return nil, ErrPollClosed
	}

	validOption := false
	for _, option := range poll.Options {
		if option.ID == optionID {
			validOption = true
			break
		}
	}

	if !validOption {
		return nil, ErrInvalidVote
	}

	vote := models.Vote{
		ID:        bson.NewObjectID(),
		PollID:    id,
		UserID:    userID,
		OptionID:  optionID,
		CreatedAt: time.Now(),
	}

	_, err = s.votes.InsertOne(ctx, vote)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, ErrAlreadyVoted
		}
		return nil, err
	}

	// MongoDB has successfully stored the vote.
	// Redis failures must not undo that vote.
	redisCtx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	redisKey := "poll:" + pollID + ":counts"

	newCount, err := s.redis.HIncrBy(
		redisCtx,
		redisKey,
		optionID,
		1,
	).Result()

	if err != nil {
		log.Printf("Redis count update failed for poll %s: %v", pollID, err)
		return &vote, nil
	}

	event := struct {
		Type     string `json:"type"`
		PollID   string `json:"poll_id"`
		OptionID string `json:"option_id"`
		Count    int64  `json:"count"`
		Time     string `json:"time"`
	}{
		Type:     "vote_update",
		PollID:   pollID,
		OptionID: optionID,
		Count:    newCount,
		Time:     time.Now().UTC().Format(time.RFC3339),
	}

	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("Failed to encode vote event: %v", err)
		return &vote, nil
	}

	if err := s.redis.Publish(redisCtx, "poll:updates", payload).Err(); err != nil {
		log.Printf("Redis publish failed: %v", err)
	}

	return &vote, nil
}

func (s *VoteService) RebuildVoteCounts(ctx context.Context) error {
	cursor, err := s.polls.Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var poll models.Poll

		if err := cursor.Decode(&poll); err != nil {
			return err
		}

		pollID := poll.ID.Hex()

		// Prevent concurrent votes for this poll during rebuilding.
		pollLock := s.getPollLock(pollID)
		pollLock.Lock()

		if err := s.rebuildPollCounts(ctx, poll); err != nil {
			pollLock.Unlock()
			return err
		}

		pollLock.Unlock()
	}

	return cursor.Err()
}

func (s *VoteService) rebuildPollCounts(
	ctx context.Context,
	poll models.Poll,
) error {
	key := "poll:" + poll.ID.Hex() + ":counts"

	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.D{
			{Key: "poll_id", Value: poll.ID},
		}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$option_id"},
			{Key: "count", Value: bson.D{
				{Key: "$sum", Value: 1},
			}},
		}}},
	}

	voteCursor, err := s.votes.Aggregate(ctx, pipeline)
	if err != nil {
		return err
	}
	defer voteCursor.Close(ctx)

	counts := make(map[string]interface{})

	for _, option := range poll.Options {
		counts[option.ID] = int64(0)
	}

	var results []struct {
		OptionID string `bson:"_id"`
		Count    int64  `bson:"count"`
	}

	if err := voteCursor.All(ctx, &results); err != nil {
		return err
	}

	for _, result := range results {
		counts[result.OptionID] = result.Count
	}

	// Replace the Redis hash with reconstructed counts.
	if err := s.redis.Del(ctx, key).Err(); err != nil {
		return err
	}

	if len(counts) > 0 {
		if err := s.redis.HSet(ctx, key, counts).Err(); err != nil {
			return err
		}
	}

	log.Printf("Rebuilt vote counts for poll %s", poll.ID.Hex())

	return nil
}
