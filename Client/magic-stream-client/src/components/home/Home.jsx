import {useEffect, useState} from "react";
import axiosClient from "../../api/axiosConfig";
import Movies from "../movies/Movies";
import Spinner from "../spinner/Spinner";
import Hero from "./Hero";

const PAGE_SIZE = 12;

const Home = () => {
  const [movies, setMovies] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [input, setInput] = useState("");
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState("");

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
  }, [search, page]);

  const submitSearch = (e) => {
    e.preventDefault();
    setPage(1);
    setSearch(input.trim());
  };

  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  if (loading) return <Spinner />;

  return (
    <div className="wrap page">
      {!search && page === 1 && <Hero />}

      <form onSubmit={submitSearch} className="search">
        <input
          className="input"
          aria-label="Search movies"
          placeholder="Search by title"
          value={input}
          onChange={(e) => setInput(e.target.value)}
        />
        <button type="submit" className="btn">
          Search
        </button>
      </form>

      <Movies movies={movies} message={message} />

      {pages > 1 && (
        <div className="pager">
          <button
            type="button"
            className="btn"
            disabled={page === 1}
            onClick={() => setPage(page - 1)}
          >
            Previous
          </button>
          <span className="muted">
            {page} / {pages}
          </span>
          <button
            type="button"
            className="btn"
            disabled={page >= pages}
            onClick={() => setPage(page + 1)}
          >
            Next
          </button>
        </div>
      )}
    </div>
  );
};

export default Home;
