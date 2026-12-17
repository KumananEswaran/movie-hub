import {useEffect, useState} from "react";
import {Button, Container, Form} from "react-bootstrap";
import {useNavigate} from "react-router-dom";
import axiosClient from "../../api/axiosConfig";
import useAuth from "../../hook/useAuth";
import useAxiosPrivate from "../../hook/useAxiosPrivate";
import Movies from "../movies/Movies";

const PAGE_SIZE = 12;

const Home = ({updateMovieReview}) => {
  const [movies, setMovies] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [input, setInput] = useState("");
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState("");
  const [reload, setReload] = useState(0);
  const {auth} = useAuth();
  const axiosPrivate = useAxiosPrivate();
  const navigate = useNavigate();

  useEffect(() => {
    // A slow response for an older search must not replace a newer one.
    let stale = false;
    axiosClient
      .get("/movies", {params: {q: search, page, limit: PAGE_SIZE}})
      .then((response) => {
        if (stale) return;
        setMovies(response.data);
        setTotal(Number(response.headers["x-total-count"] ?? 0));
        setMessage(response.data.length === 0 ? "No movies found" : "");
      })
      .catch((error) => {
        console.error("Error fetching movies:", error);
        if (!stale) setMessage("Could not load movies");
      })
      .finally(() => {
        if (!stale) setLoading(false);
      });
    return () => {
      stale = true;
    };
  }, [search, page, reload]);

  const submitSearch = (e) => {
    e.preventDefault();
    setPage(1);
    setSearch(input.trim());
  };

  const deleteMovie = async (movie) => {
    if (!window.confirm(`Delete "${movie.title}"?`)) return;
    try {
      await axiosPrivate.delete(`/movie/${movie.imdb_id}`);
      // Step back if that was the last movie on this page.
      if (movies.length === 1 && page > 1) setPage(page - 1);
      else setReload((n) => n + 1);
    } catch (error) {
      console.error("Error deleting movie:", error);
      window.alert("Could not delete the movie");
    }
  };

  const isAdmin = auth?.role === "ADMIN";
  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  if (loading) return <h2>Loading...</h2>;

  return (
    <Container>
      <Form onSubmit={submitSearch} className="d-flex gap-2 mt-4">
        <Form.Control
          aria-label="Search movies"
          placeholder="Search by title"
          value={input}
          onChange={(e) => setInput(e.target.value)}
        />
        <Button type="submit">Search</Button>
      </Form>

      <Movies
        movies={movies}
        message={message}
        updateMovieReview={updateMovieReview}
        onEdit={
          isAdmin
            ? (movie) => navigate(`/admin/movies/${movie.imdb_id}`)
            : undefined
        }
        onDelete={isAdmin ? deleteMovie : undefined}
      />

      {pages > 1 && (
        <div className="d-flex justify-content-center align-items-center gap-3">
          <Button disabled={page === 1} onClick={() => setPage(page - 1)}>
            Previous
          </Button>
          <span>
            Page {page} of {pages}
          </span>
          <Button disabled={page >= pages} onClick={() => setPage(page + 1)}>
            Next
          </Button>
        </div>
      )}
    </Container>
  );
};

export default Home;
