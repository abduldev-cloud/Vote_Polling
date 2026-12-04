
import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import api from "../services/api";

function PollDetails() {
    const { id } = useParams();
    const { user } = useAuth();

    const [poll, setPoll] = useState(null);
    const [counts, setCounts] = useState({});
    const [selectedOption, setSelectedOption] = useState("");
    const [loading, setLoading] = useState(true);
    const [voting, setVoting] = useState(false);
    const [error, setError] = useState("");
    const [message, setMessage] = useState("");
    const [connected, setConnected] = useState(false);

    useEffect(() => {
        let socket;

        const loadPoll = async () => {
            try {
                const response = await api.get(`/polls/${id}`);
                setPoll(response.data.poll);
            } catch {
                setError("Unable to load this poll.");
            } finally {
                setLoading(false);
            }
        };

        loadPoll();

        const deriveWsUrl = () => {
            if (import.meta.env.VITE_WS_URL) {
                return import.meta.env.VITE_WS_URL.replace(/\/+$/, "");
            }
            if (import.meta.env.VITE_API_URL) {
                return import.meta.env.VITE_API_URL
                    .replace(/\/api\/?$/, "")
                    .replace(/^https:/, "wss:")
                    .replace(/^http:/, "ws:")
                    .replace(/\/+$/, "");
            }
            return "ws://localhost:5000";
        };

        const wsUrl = deriveWsUrl();

        socket = new WebSocket(
            `${wsUrl}/api/polls/${id}/ws`
        );

        socket.onopen = () => setConnected(true);
        socket.onclose = () => setConnected(false);
        socket.onerror = () => setConnected(false);

        socket.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);

                if (data.type === "snapshot") {
                    setCounts(data.counts || {});
                }

                if (data.type === "vote_update") {
                    setCounts((previous) => ({
                        ...previous,
                        [data.option_id]: data.count,
                    }));
                }
            } catch {
                console.error("Invalid WebSocket message");
            }
        };

        return () => {
            if (socket) socket.close();
        };
    }, [id]);

    const castVote = async () => {
        if (!user) {
            setError("Please log in before voting.");
            return;
        }

        if (!selectedOption) {
            setError("Please select an option.");
            return;
        }

        setVoting(true);
        setError("");
        setMessage("");

        try {
            await api.post(`/polls/${id}/vote`, {
                option_id: selectedOption,
            });

            setMessage("Vote submitted successfully!");
        } catch (err) {
            setError(err.response?.data?.error || "Unable to submit vote.");
        } finally {
            setVoting(false);
        }
    };

    if (loading) return <p>Loading poll...</p>;
    if (!poll) return <p>{error || "Poll not found."}</p>;

    const totalVotes = Object.values(counts).reduce(
        (sum, count) => sum + Number(count),
        0
    );

    return (
        <div className="poll-details">
            <Link to="/dashboard">← Back to Dashboard</Link>

            <div className="poll-details-card">
                <h1>{poll.question}</h1>

                <p>
                    Status: {poll.status}
                    {" | "}
                    Live connection: {connected ? "Connected" : "Disconnected"}
                </p>

                <h3>Cast your vote</h3>

                {poll.options.map((option) => {
                    const count = Number(counts[option.id] || 0);
                    const percentage = totalVotes
                        ? Math.round((count / totalVotes) * 100)
                        : 0;

                    return (
                        <div className="poll-option" key={option.id}>
                            <label>
                                <input
                                    type="radio"
                                    name="poll-option"
                                    value={option.id}
                                    checked={selectedOption === option.id}
                                    onChange={() => setSelectedOption(option.id)}
                                    disabled={!user || poll.status !== "active"}
                                />
                                {option.text}
                            </label>

                            <div className="result-info">
                                <div className="result-bar">
                                    <div
                                        className="result-fill"
                                        style={{ width: `${percentage}%` }}
                                    />
                                </div>

                                <span>
                                    {count} votes ({percentage}%)
                                </span>
                            </div>
                        </div>
                    );
                })}

                <button
                    onClick={castVote}
                    disabled={
                        voting ||
                        !user ||
                        poll.status !== "active"
                    }
                >
                    {voting ? "Submitting..." : "Submit Vote"}
                </button>

                {!user && <p>Please log in to vote.</p>}

                {error && <p className="error-message">{error}</p>}
                {message && <p className="success-message">{message}</p>}

                <h3>Total votes: {totalVotes}</h3>
            </div>
        </div>
    );
}

export default PollDetails;
