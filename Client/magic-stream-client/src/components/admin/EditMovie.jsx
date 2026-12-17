import {useEffect, useState} from "react";
import {useNavigate, useParams} from "react-router-dom";
import useAxiosPrivate from "../../hook/useAxiosPrivate";
import Spinner from "../spinner/Spinner";
import Field from "../ui/Field";
import GenrePicker from "../ui/GenrePicker";

const EditMovie = () => {
  const {imdb_id} = useParams();
  const [movie, setMovie] = useState(null);
  const [genres, setGenres] = useState([]);
  const [error, setError] = useState("");
  const axiosPrivate = useAxiosPrivate();
  const navigate = useNavigate();

  useEffect(() => {
    Promise.all([
      axiosPrivate.get(`/movie/${imdb_id}`),
      axiosPrivate.get("/genres"),
    ])
      .then(([movieResponse, genreResponse]) => {
        setMovie(movieResponse.data);
        setGenres(genreResponse.data);
      })
      .catch(() => setError("Could not load the movie"));
  }, [axiosPrivate, imdb_id]);

  const change = (field) => (e) =>
    setMovie({...movie, [field]: e.target.value});

  const save = async (e) => {
    e.preventDefault();
    setError("");
    const {title, poster_path, youtube_id, genre} = movie;
    try {
      await axiosPrivate.patch(`/movie/${imdb_id}`, {
        title,
        poster_path,
        youtube_id,
        genre,
      });
      navigate(`/movie/${imdb_id}`);
    } catch (err) {
      setError(err.response?.data?.error ?? "Could not save the movie");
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

  const fields = [
    ["title", "Title"],
    ["poster_path", "Poster URL"],
    ["youtube_id", "YouTube trailer ID"],
  ];

  return (
    <div className="wrap medium page">
      <h2>Edit movie</h2>
      {error && <p className="notice notice-error">{error}</p>}
      <form onSubmit={save}>
        {fields.map(([name, label]) => (
          <Field key={name} label={label} value={movie[name]} onChange={change(name)} required />
        ))}
        <GenrePicker
          label="Genres"
          genres={genres}
          selected={movie.genre}
          onChange={(genre) => setMovie({...movie, genre})}
        />
        <div className="row">
          <button type="submit" className="btn btn-primary" disabled={movie.genre.length === 0}>
            Save
          </button>
          <button type="button" className="btn" onClick={() => navigate(`/movie/${imdb_id}`)}>
            Cancel
          </button>
        </div>
      </form>
    </div>
  );
};

export default EditMovie;
