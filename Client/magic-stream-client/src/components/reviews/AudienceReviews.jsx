import {useCallback, useEffect, useState} from "react";
import {Link} from "react-router-dom";
import axiosClient from "../../api/axiosConfig";
import useAuth from "../../hook/useAuth";
import useAxiosPrivate from "../../hook/useAxiosPrivate";
import ReviewForm from "./ReviewForm";

const POLL_MS = 3000;
const isWaiting = (r) => r.status === "pending" || r.status === "processing";

const Verdict = ({review, isOwn}) => {
  if (isWaiting(review)) return <span className="small muted">Analysing…</span>;
  if (review.status === "failed") {
    return (
      <span className="small muted">
        {isOwn ? "Couldn’t be analysed. Edit it to try again." : "Not rated"}
      </span>
    );
  }
  return <span className="verdict">{review.ranking.ranking_name}</span>;
};

const AudienceReviews = ({imdbId, onScoresChange}) => {
  const [reviews, setReviews] = useState(null);
  const [editing, setEditing] = useState(false);
  const [error, setError] = useState("");
  const {auth} = useAuth();
  const axiosPrivate = useAxiosPrivate();
  const listPath = `/movie/${imdbId}/reviews`;

  const load = useCallback(
    () =>
      axiosClient
        .get(listPath)
        .then(({data}) => setReviews(data))
        .catch(() => setError("Could not load reviews")),
    [listPath],
  );

  useEffect(() => {
    load();
  }, [load]);

  const own = reviews?.find((r) => r.user_id === auth?.user_id);
  const waiting = own !== undefined && isWaiting(own);

  // Ranking happens in the background, so check back until it's done.
  useEffect(() => {
    if (!waiting) return;
    const timer = setInterval(load, POLL_MS);
    return () => clearInterval(timer);
  }, [waiting, load]);

  // The movie's average moves whenever a review starts or stops counting.
  const scored = reviews?.filter((r) => r.status === "done").length;
  useEffect(() => {
    if (scored !== undefined) onScoresChange();
  }, [scored, onScoresChange]);

  const post = async (text) => {
    const {data} = await axiosPrivate.post(listPath, {text});
    setReviews((list) => [data, ...list]);
  };

  const save = async (text) => {
    const {data} = await axiosPrivate.patch(`/reviews/${own.id}`, {text});
    setReviews((list) => list.map((r) => (r.id === data.id ? data : r)));
    setEditing(false);
  };

  const remove = async (review) => {
    if (!window.confirm("Delete this review?")) return;
    setError("");
    try {
      await axiosPrivate.delete(`/reviews/${review.id}`);
      setReviews((list) => list.filter((r) => r.id !== review.id));
      setEditing(false);
    } catch (err) {
      setError(err.response?.data?.error ?? "Could not delete the review");
    }
  };

  return (
    <section className="reviews">
      <h2>Audience reviews</h2>
      {error && <p className="notice notice-error">{error}</p>}

      {!auth && (
        <p>
          <Link to="/login">Sign in</Link> to write a review.
        </p>
      )}
      {auth && reviews && !own && <ReviewForm label="Your review" submitLabel="Post review" onSubmit={post} />}

      {reviews?.length === 0 && <p className="muted">No audience reviews yet.</p>}
      <ul className="review-list">
        {reviews?.map((review) => (
          <li key={review.id} className="review">
            <div className="row">
              <strong>{review === own ? "You" : review.author}</strong>
              <span role="status">
                <Verdict review={review} isOwn={review === own} />
              </span>
            </div>
            {review === own && editing ? (
              <ReviewForm
                label="Edit your review"
                submitLabel="Save"
                initialText={review.text}
                onSubmit={save}
                onCancel={() => setEditing(false)}
              />
            ) : (
              <>
                <p className="review-text">{review.text}</p>
                <div className="row">
                  {review === own && (
                    <button type="button" className="btn" onClick={() => setEditing(true)}>
                      Edit
                    </button>
                  )}
                  {(review === own || auth?.role === "ADMIN") && (
                    <button type="button" className="btn btn-danger" onClick={() => remove(review)}>
                      Delete
                    </button>
                  )}
                </div>
              </>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
};

export default AudienceReviews;
