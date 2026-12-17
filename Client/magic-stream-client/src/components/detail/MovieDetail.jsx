import {useCallback, useEffect, useState} from "react";
import {Link, useNavigate, useParams} from "react-router-dom";
import axiosClient from "../../api/axiosConfig";
import useAuth from "../../hook/useAuth";
import useAxiosPrivate from "../../hook/useAxiosPrivate";
import AudienceReviews from "../reviews/AudienceReviews";
import Spinner from "../spinner/Spinner";

const MovieDetail = () => {
  const {imdb_id} = useParams();
  const [movie, setMovie] = useState(null);
  const [error, setError] = useState("");
  const {auth} = useAuth();
  const axiosPrivate = useAxiosPrivate();
  const navigate = useNavigate();

  const loadMovie = useCallback(
    () =>
      axiosClient
        .get(`/movie/${imdb_id}`)
        .then(({data}) => setMovie(data))
        .catch(() => setError("Could not load this movie")),
    [imdb_id],
  );

  useEffect(() => {
    loadMovie();
  }, [loadMovie]);

  const remove = async () => {
    if (!window.confirm(`Delete "${movie.title}"?`)) return;
    try {
      await axiosPrivate.delete(`/movie/${imdb_id}`);
      navigate("/");
    } catch (err) {
      setError(err.response?.data?.error ?? "Could not delete the movie");
    }
  };

  if (!movie) {
    return error ? (
      <div className="wrap page">
        <p className="notice notice-error">{error}</p>
      </div>
    ) : (
      <Spinner />
    );
  }

  return (
    <div className="wrap page">
      {error && <p className="notice notice-error">{error}</p>}
      <iframe
        className="player"
        src={`https://www.youtube-nocookie.com/embed/${encodeURIComponent(movie.youtube_id)}`}
        title={`${movie.title} trailer`}
        referrerPolicy="strict-origin-when-cross-origin"
        allow="encrypted-media; picture-in-picture; fullscreen"
        allowFullScreen
      />
      <div className="detail">
        <img className="poster" src={movie.poster_path} alt="" />
        <div>
          <h1>{movie.title}</h1>
          <p className="muted">
            {movie.genre.map((g) => g.genre_name).join(" · ")}
            {movie.ranking.ranking_value !== 999 &&
              ` · ${movie.ranking.ranking_name}`}
            {movie.audience_count > 0 &&
              ` from ${movie.audience_count} ${movie.audience_count === 1 ? "review" : "reviews"}`}
          </p>
          {movie.admin_review && (
            <>
              <h3>Editor’s note</h3>
              <p>{movie.admin_review}</p>
            </>
          )}
          {auth?.role === "ADMIN" && (
            <div className="row">
              <Link to={`/review/${imdb_id}`} className="btn btn-primary">
                Editor’s note
              </Link>
              <Link to={`/admin/movies/${imdb_id}`} className="btn">
                Edit
              </Link>
              <button type="button" className="btn btn-danger" onClick={remove}>
                Delete
              </button>
            </div>
          )}
        </div>
      </div>
      <AudienceReviews key={imdb_id} imdbId={imdb_id} onScoresChange={loadMovie} />
    </div>
  );
};

export default MovieDetail;
