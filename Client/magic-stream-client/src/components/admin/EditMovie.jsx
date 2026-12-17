import {useEffect, useState} from "react";
import {Alert, Button, Container, Form} from "react-bootstrap";
import {useNavigate, useParams} from "react-router-dom";
import useAxiosPrivate from "../../hook/useAxiosPrivate";
import Spinner from "../spinner/Spinner";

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

  const changeGenres = (e) => {
    const ids = Array.from(e.target.selectedOptions, (o) => Number(o.value));
    setMovie({...movie, genre: genres.filter((g) => ids.includes(g.genre_id))});
  };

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
      navigate("/");
    } catch (err) {
      setError(err.response?.data?.error ?? "Could not save the movie");
    }
  };

  if (!movie) {
    return error ? <Alert variant="danger">{error}</Alert> : <Spinner />;
  }

  const fields = [
    ["title", "Title"],
    ["poster_path", "Poster URL"],
    ["youtube_id", "YouTube trailer ID"],
  ];

  return (
    <Container className="py-4" style={{maxWidth: 600}}>
      <h2 className="mb-3">Edit movie</h2>
      {error && <Alert variant="danger">{error}</Alert>}
      <Form onSubmit={save}>
        {fields.map(([name, label]) => (
          <Form.Group key={name} controlId={name} className="mb-3">
            <Form.Label>{label}</Form.Label>
            <Form.Control value={movie[name]} onChange={change(name)} required />
          </Form.Group>
        ))}
        <Form.Group controlId="genre" className="mb-3">
          <Form.Label>Genres</Form.Label>
          <Form.Select
            multiple
            required
            value={movie.genre.map((g) => String(g.genre_id))}
            onChange={changeGenres}
          >
            {genres.map((g) => (
              <option key={g.genre_id} value={g.genre_id}>
                {g.genre_name}
              </option>
            ))}
          </Form.Select>
        </Form.Group>
        <Button type="submit" className="me-2">
          Save
        </Button>
        <Button variant="secondary" onClick={() => navigate("/")}>
          Cancel
        </Button>
      </Form>
    </Container>
  );
};

export default EditMovie;
