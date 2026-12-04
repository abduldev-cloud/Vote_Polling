
import { useEffect, useState } from "react";
import { useAuth } from "../context/AuthContext";
import api from "../services/api";
import { Link } from "react-router-dom";

function toDateTimeLocal(value) {
    if (!value) return "";

    const date = new Date(value);
    const offset = date.getTimezoneOffset() * 60000;

    return new Date(date.getTime() - offset)
        .toISOString()
        .slice(0, 16);
}

function Dashboard() {
    const { user, logout } = useAuth();

    const [polls, setPolls] = useState([]);
    const [question, setQuestion] = useState("");
    const [options, setOptions] = useState(["", ""]);
    const [loading, setLoading] = useState(true);
    const [creating, setCreating] = useState(false);
    const [error, setError] = useState("");
    const [message, setMessage] = useState("");

    const [editingPollId, setEditingPollId] = useState(null);
    const [editQuestion, setEditQuestion] = useState("");
    const [editExpiry, setEditExpiry] = useState("");

    const [actionLoading, setActionLoading] = useState(null);

    const currentUserId = user?.id || user?._id;

    const fetchPolls = async () => {
        try {
            const response = await api.get("/polls");
            setPolls(response.data.polls || []);
        } catch (err) {
            setError("Failed to load polls");
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchPolls();
    }, []);

    const addOption = () => {
        if (options.length < 10) {
            setOptions([...options, ""]);
        }
    };

    const updateOption = (index, value) => {
        const updated = [...options];
        updated[index] = value;
        setOptions(updated);
    };

    const removeOption = (index) => {
        if (options.length > 2) {
            setOptions(options.filter((_, i) => i !== index));
        }
    };

    const createPoll = async (e) => {
        e.preventDefault();
        setError("");
        setMessage("");

        const cleanOptions = options.map((option) => option.trim());

        if (cleanOptions.some((option) => !option)) {
            setError("All options must be filled");
            return;
        }

        setCreating(true);

        try {
            await api.post("/polls", {
                question: question.trim(),
                options: cleanOptions,
            });

            setQuestion("");
            setOptions(["", ""]);
            setMessage("Poll created successfully");

            await fetchPolls();
        } catch (err) {
            setError(err.response?.data?.error || "Failed to create poll");
        } finally {
            setCreating(false);
        }
    };

    const startEditing = (poll) => {
        setEditingPollId(poll.id);
        setEditQuestion(poll.question);
        setEditExpiry(toDateTimeLocal(poll.expires_at));
        setError("");
        setMessage("");
    };

    const cancelEditing = () => {
        setEditingPollId(null);
        setEditQuestion("");
        setEditExpiry("");
    };

    const updatePoll = async (e, poll) => {
        e.preventDefault();
        setError("");
        setMessage("");

        const cleanQuestion = editQuestion.trim();

        if (cleanQuestion.length < 5 || cleanQuestion.length > 200) {
            setError("Question must contain 5 to 200 characters");
            return;
        }

        setActionLoading(poll.id);

        try {
            await api.put(`/polls/${poll.id}`, {
                question: cleanQuestion,
                options: poll.options.map((option) => option.text),
                expires_at: editExpiry
                    ? new Date(editExpiry).toISOString()
                    : null,
            });

            cancelEditing();
            setMessage("Poll updated successfully");
            await fetchPolls();
        } catch (err) {
            setError(err.response?.data?.error || "Failed to update poll");
        } finally {
            setActionLoading(null);
        }
    };

    const closePoll = async (poll) => {
        const confirmed = window.confirm(
            `Are you sure you want to close "${poll.question}"? Voting will stop.`
        );

        if (!confirmed) return;

        setError("");
        setMessage("");
        setActionLoading(poll.id);

        try {
            await api.patch(`/polls/${poll.id}/close`);

            setMessage("Poll closed successfully");
            await fetchPolls();
        } catch (err) {
            setError(err.response?.data?.error || "Failed to close poll");
        } finally {
            setActionLoading(null);
        }
    };

    const deletePoll = async (poll) => {
        const confirmed = window.confirm(
            `Are you sure you want to permanently delete "${poll.question}"? This cannot be undone.`
        );

        if (!confirmed) return;

        setError("");
        setMessage("");
        setActionLoading(poll.id);

        try {
            await api.delete(`/polls/${poll.id}`);

            if (editingPollId === poll.id) {
                cancelEditing();
            }

            setMessage("Poll deleted successfully");
            await fetchPolls();
        } catch (err) {
            setError(err.response?.data?.error || "Failed to delete poll");
        } finally {
            setActionLoading(null);
        }
    };

    return (
        <div className="dashboard">
            <header className="dashboard-header">
                <div>
                    <h1>Polling Dashboard</h1>
                    <p>Welcome, {user?.name}</p>
                </div>

                <button onClick={logout}>Logout</button>
            </header>

            {error && <p className="error-message">{error}</p>}
            {message && <p className="success-message">{message}</p>}

            <section className="create-poll">
                <h2>Create a Poll</h2>

                <form onSubmit={createPoll}>
                    <label>Poll Question</label>
                    <input
                        value={question}
                        onChange={(e) => setQuestion(e.target.value)}
                        placeholder="Enter your question"
                        minLength={5}
                        maxLength={200}
                        required
                    />

                    <label>Options</label>

                    {options.map((option, index) => (
                        <div className="option-input" key={index}>
                            <input
                                value={option}
                                onChange={(e) =>
                                    updateOption(index, e.target.value)
                                }
                                placeholder={`Option ${index + 1}`}
                                maxLength={100}
                                required
                            />

                            {options.length > 2 && (
                                <button
                                    type="button"
                                    onClick={() => removeOption(index)}
                                >
                                    Remove
                                </button>
                            )}
                        </div>
                    ))}

                    {options.length < 10 && (
                        <button type="button" onClick={addOption}>
                            + Add Option
                        </button>
                    )}

                    <button type="submit" disabled={creating}>
                        {creating ? "Creating..." : "Create Poll"}
                    </button>
                </form>
            </section>

            <section className="poll-list">
                <h2>Available Polls ({polls.length})</h2>

                {loading ? (
                    <p>Loading polls...</p>
                ) : polls.length === 0 ? (
                    <p>No polls available. Create your first poll!</p>
                ) : (
                    polls.map((poll) => {
                        const isOwner =
                            currentUserId &&
                            String(poll.created_by) === String(currentUserId);

                        const isEditing = editingPollId === poll.id;
                        const isBusy = actionLoading === poll.id;
                        const isActive = poll.status === "active";

                        return (
                            <div className="poll-card" key={poll.id}>
                                <div className="poll-card-header">
                                    <h3>{poll.question}</h3>

                                    <span
                                        className={`poll-status ${isActive ? "active" : "closed"
                                            }`}
                                    >
                                        {poll.status}
                                    </span>
                                </div>

                                <p>
                                    {poll.options?.length || 0} options
                                </p>

                                {poll.expires_at && (
                                    <p className="poll-expiry">
                                        Expires:{" "}
                                        {new Date(
                                            poll.expires_at
                                        ).toLocaleString()}
                                    </p>
                                )}

                                <Link to={`/polls/${poll.id}`}>
                                    View Poll & Vote →
                                </Link>

                                {isOwner && (
                                    <div className="management-controls">
                                        {isActive && !isEditing && (
                                            <>
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        startEditing(poll)
                                                    }
                                                    disabled={isBusy}
                                                >
                                                    Edit
                                                </button>

                                                <button
                                                    type="button"
                                                    className="close-button"
                                                    onClick={() =>
                                                        closePoll(poll)
                                                    }
                                                    disabled={isBusy}
                                                >
                                                    Close Poll
                                                </button>
                                            </>
                                        )}

                                        <button
                                            type="button"
                                            className="delete-button"
                                            onClick={() => deletePoll(poll)}
                                            disabled={isBusy}
                                        >
                                            {isBusy ? "Processing..." : "Delete"}
                                        </button>
                                    </div>
                                )}

                                {isOwner && isEditing && (
                                    <form
                                        className="edit-poll-form"
                                        onSubmit={(e) =>
                                            updatePoll(e, poll)
                                        }
                                    >
                                        <h3>Edit Poll</h3>

                                        <label>Question</label>
                                        <input
                                            value={editQuestion}
                                            onChange={(e) =>
                                                setEditQuestion(e.target.value)
                                            }
                                            minLength={5}
                                            maxLength={200}
                                            required
                                        />

                                        <label>Expiry Date and Time</label>
                                        <input
                                            type="datetime-local"
                                            value={editExpiry}
                                            onChange={(e) =>
                                                setEditExpiry(e.target.value)
                                            }
                                        />

                                        <p className="edit-note">
                                            Poll options cannot be changed
                                            through this form.
                                        </p>

                                        <button
                                            type="submit"
                                            disabled={isBusy}
                                        >
                                            {isBusy ? "Saving..." : "Save Changes"}
                                        </button>

                                        <button
                                            type="button"
                                            className="cancel-button"
                                            onClick={cancelEditing}
                                            disabled={isBusy}
                                        >
                                            Cancel
                                        </button>
                                    </form>
                                )}
                            </div>
                        );
                    })
                )}
            </section>
        </div>
    );
}

export default Dashboard;
