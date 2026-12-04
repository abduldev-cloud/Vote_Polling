package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"realtime-polling/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrInvalidPoll  = errors.New("invalid poll data")
	ErrPollNotFound = errors.New("poll not found")
	ErrNotPollOwner = errors.New("you are not the poll owner")
	ErrPollClosed   = errors.New("poll is closed or expired")
	ErrPollHasVotes = errors.New("poll options cannot be changed after votes have been cast")
)

type PollService struct {
	client *mongo.Client
	polls  *mongo.Collection
	votes  *mongo.Collection
	redis  *redis.Client
}

func NewPollService(client *mongo.Client, polls, votes *mongo.Collection, redisClient *redis.Client) *PollService {
	return &PollService{client: client, polls: polls, votes: votes, redis: redisClient}
}

type CreatePollInput struct {
	Question  string
	Options   []string
	ExpiresAt *time.Time
}

func (s *PollService) CreatePoll(
	ctx context.Context,
	userID bson.ObjectID,
	input CreatePollInput,
) (*models.Poll, error) {

	question := strings.TrimSpace(input.Question)

	if len(question) < 5 || len(question) > 200 {
		return nil, ErrInvalidPoll
	}

	if len(input.Options) < 2 || len(input.Options) > 10 {
		return nil, ErrInvalidPoll
	}

	options := make([]models.PollOption, 0, len(input.Options))
	seen := make(map[string]bool)

	for _, option := range input.Options {
		option = strings.TrimSpace(option)

		if len(option) == 0 || len(option) > 100 {
			return nil, ErrInvalidPoll
		}

		key := strings.ToLower(option)
		if seen[key] {
			return nil, ErrInvalidPoll
		}
		seen[key] = true

		options = append(options, models.PollOption{
			ID:   uuid.NewString(),
			Text: option,
		})
	}

	if input.ExpiresAt != nil && !input.ExpiresAt.After(time.Now()) {
		return nil, ErrInvalidPoll
	}

	poll := models.Poll{
		ID:        bson.NewObjectID(),
		Question:  question,
		Options:   options,
		CreatedBy: userID,
		Status:    models.PollStatusActive,
		ExpiresAt: input.ExpiresAt,
		CreatedAt: time.Now(),
	}

	if _, err := s.polls.InsertOne(ctx, poll); err != nil {
		return nil, err
	}

	return &poll, nil
}

func (s *PollService) GetAllPolls(ctx context.Context) ([]models.Poll, error) {
	var polls []models.Poll

	cursor, err := s.polls.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &polls); err != nil {
		return nil, err
	}

	if polls == nil {
		polls = []models.Poll{}
	}

	return polls, nil
}

func (s *PollService) GetPollByID(
	ctx context.Context,
	pollID string,
) (*models.Poll, error) {

	id, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		return nil, ErrPollNotFound
	}

	var poll models.Poll

	err = s.polls.FindOne(ctx, bson.M{"_id": id}).Decode(&poll)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPollNotFound
		}
		return nil, err
	}

	return &poll, nil
}

func (s *PollService) UpdatePoll(
	ctx context.Context,
	pollID string,
	userID bson.ObjectID,
	question string,
	options []string,
	expiresAt *time.Time,
) (*models.Poll, error) {

	poll, err := s.GetPollByID(ctx, pollID)
	if err != nil {
		return nil, err
	}

	if poll.CreatedBy != userID {
		return nil, ErrNotPollOwner
	}

	if poll.Status != models.PollStatusActive ||
		(poll.ExpiresAt != nil && !poll.ExpiresAt.After(time.Now())) {
		return nil, ErrPollClosed
	}

	question = strings.TrimSpace(question)

	if len(question) < 5 || len(question) > 200 {
		return nil, ErrInvalidPoll
	}

	if len(options) < 2 || len(options) > 10 {
		return nil, ErrInvalidPoll
	}

	updatedOptions := make([]models.PollOption, 0, len(options))
	seen := make(map[string]bool)

	for i, option := range options {
		option = strings.TrimSpace(option)

		if len(option) == 0 || len(option) > 100 {
			return nil, ErrInvalidPoll
		}

		key := strings.ToLower(option)
		if seen[key] {
			return nil, ErrInvalidPoll
		}
		seen[key] = true

		// Preserve option IDs when the option remains at the same position.
		optionID := ""
		if i < len(poll.Options) && strings.EqualFold(poll.Options[i].Text, option) {
			optionID = poll.Options[i].ID
		} else {
			optionID = uuid.NewString()
		}

		updatedOptions = append(updatedOptions, models.PollOption{
			ID:   optionID,
			Text: option,
		})
	}

	if expiresAt != nil && !expiresAt.After(time.Now()) {
		return nil, ErrInvalidPoll
	}

	// Check whether this poll already has votes.
	voteCount, err := s.votes.CountDocuments(ctx, bson.M{
		"poll_id": poll.ID,
	})
	if err != nil {
		return nil, err
	}

	if voteCount > 0 {
		if len(options) != len(poll.Options) {
			return nil, ErrPollHasVotes
		}

		for i, option := range options {
			if strings.TrimSpace(option) != poll.Options[i].Text {
				return nil, ErrPollHasVotes
			}
		}
	}

	update := bson.M{
		"question":   question,
		"options":    updatedOptions,
		"expires_at": expiresAt,
	}

	result, err := s.polls.UpdateOne(
		ctx,
		bson.M{
			"_id":        poll.ID,
			"created_by": userID,
			"status":     models.PollStatusActive,
		},
		bson.M{"$set": update},
	)
	if err != nil {
		return nil, err
	}

	if result.MatchedCount == 0 {
		return nil, ErrPollClosed
	}

	poll.Question = question
	poll.Options = updatedOptions
	poll.ExpiresAt = expiresAt

	return poll, nil
}

func (s *PollService) DeletePoll(
	ctx context.Context,
	pollID string,
	userID bson.ObjectID,
) error {
	id, err := bson.ObjectIDFromHex(pollID)
	if err != nil {
		return fmt.Errorf("invalid poll ID")
	}

	// ownerID, err := bson.ObjectIDFromHex(userID)
	// if err != nil {
	// 	return fmt.Errorf("invalid user ID")
	// }

	session, err := s.client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(
		ctx,
		func(txCtx context.Context) (any, error) {

			// Verify poll ownership.
			var poll models.Poll

			err := s.polls.FindOne(txCtx, bson.M{
				"_id":        id,
				"created_by": userID,
			}).Decode(&poll)

			if err != nil {
				return nil, err
			}

			// Delete all votes belonging to this poll.
			_, err = s.votes.DeleteMany(txCtx, bson.M{
				"poll_id": id,
			})
			if err != nil {
				return nil, err
			}

			// Delete the poll.
			result, err := s.polls.DeleteOne(txCtx, bson.M{
				"_id":        id,
				"created_by": userID,
			})
			if err != nil {
				return nil, err
			}

			if result.DeletedCount == 0 {
				return nil, fmt.Errorf("poll not found or unauthorized")
			}

			return nil, nil
		},
	)

	if err != nil {
		return err
	}

	// MongoDB deletion succeeded. Clean up Redis separately.
	if s.redis == nil {
		log.Printf("Redis client not configured; skipping cleanup for poll %s", id.Hex())
		return nil
	}

	cleanupCtx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	canonicalID := id.Hex()
	redisKey := "poll:" + canonicalID + ":counts"

	if err := s.redis.Del(cleanupCtx, redisKey).Err(); err != nil {
		log.Printf("Failed to clean Redis counts for poll %s: %v", canonicalID, err)
	}

	event := map[string]string{
		"type":    "poll_deleted",
		"poll_id": canonicalID,
	}

	eventData, marshalErr := json.Marshal(event)
	if marshalErr != nil {
		log.Printf("Failed to marshal poll deletion event for poll %s: %v", canonicalID, marshalErr)
		return nil
	}

	if err := s.redis.Publish(
		cleanupCtx,
		"poll:updates",
		eventData,
	).Err(); err != nil {
		log.Printf("Failed to publish poll deletion event for poll %s: %v", canonicalID, err)
	}

	return nil
}
func (s *PollService) ClosePoll(
	ctx context.Context,
	pollID string,
	userID bson.ObjectID,
) error {

	poll, err := s.GetPollByID(ctx, pollID)
	if err != nil {
		return err
	}

	if poll.CreatedBy != userID {
		return ErrNotPollOwner
	}

	if poll.Status != models.PollStatusActive {
		return ErrPollClosed
	}

	result, err := s.polls.UpdateOne(
		ctx,
		bson.M{
			"_id":        poll.ID,
			"created_by": userID,
			"status":     models.PollStatusActive,
		},
		bson.M{
			"$set": bson.M{
				"status": models.PollStatusClosed,
			},
		},
	)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return ErrPollClosed
	}

	return nil
}
