import {useEffect, useState} from "react";
import {Link, useNavigate, useParams} from "react-router-dom";
import axiosClient from "../../api/axiosConfig";
import useAxiosPrivate from "../../hook/useAxiosPrivate";
import Spinner from "../spinner/Spinner";
import Field from "../ui/Field";

const Review = () => {
  const {imdb_id} = useParams();
  const [movie, setMovie] = useState(null);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const axiosPrivate = useAxiosPrivate();
  const navigate = useNavigate();

  useEffect(() => {
    axiosClient
      .get(`/movie/${imdb_id}`)
      .then(({data}) => {
        setMovie(data);
        setText(data.admin_review ?? "");
      })
      .catch(() => setError("Could not load this movie"));
  }, [imdb_id]);

  const submit = async (e) => {
    e.preventDefault();
    setSaving(true);
    setError("");
    try {
      await axiosPrivate.patch(`/updatereview/${imdb_id}`, {
        admin_review: text,
      });
      navigate(`/movie/${imdb_id}`);
    } catch (err) {
      setError(err.response?.data?.error ?? "Could not save the note");
      setSaving(false);
    }
  };

  if (!movie && !error) return <Spinner />;

  return (
    <div className="wrap medium page">
      <h2>{movie ? `Editor’s note for ${movie.title}` : "Editor’s note"}</h2>
      {error && <p className="notice notice-error">{error}</p>}
      {movie && (
        <form onSubmit={submit}>
          <Field
            label="Note"
            as="textarea"
            rows={8}
            value={text}
            onChange={(e) => setText(e.target.value)}
            required
          />
          <div className="row">
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? "Ranking..." : "Save note"}
            </button>
            <Link to={`/movie/${imdb_id}`} className="btn">
              Cancel
            </Link>
          </div>
        </form>
      )}
    </div>
  );
};

export default Review;
