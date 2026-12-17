import {useState} from "react";
import useAxiosPrivate from "../../hook/useAxiosPrivate";

const MAX_SELECTED = 20;

const ImportMovies = () => {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState([]);
  const [selected, setSelected] = useState([]);
  const [report, setReport] = useState([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const axiosPrivate = useAxiosPrivate();

  const run = async (request) => {
    setBusy(true);
    setError("");
    try {
      await request();
    } catch (err) {
      setError(err.response?.data?.error ?? "Something went wrong");
    } finally {
      setBusy(false);
    }
  };

  const search = (e) => {
    e.preventDefault();
    run(async () => {
      const {data} = await axiosPrivate.get("/admin/tmdb/search", {
        params: {q: query},
      });
      setResults(data);
      setSelected([]);
      setReport([]);
      if (data.length === 0) setError("No movies found");
    });
  };

  const importSelected = () =>
    run(async () => {
      const {data} = await axiosPrivate.post("/admin/tmdb/import", {
        ids: selected,
      });
      setReport(data);
      setSelected([]);
    });

  const toggle = (id) =>
    setSelected((ids) =>
      ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id],
    );

  return (
    <div className="wrap page">
      <h2>Import from TMDB</h2>
      <form onSubmit={search} className="search">
        <input
          className="input"
          aria-label="Movie title"
          placeholder="Search by title"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          required
        />
        <button type="submit" className="btn" disabled={busy}>
          Search
        </button>
      </form>

      {error && <p className="notice notice-error">{error}</p>}
      {report.map((item) => (
        <p key={item.tmdb_id} className="notice">
          {item.title || item.tmdb_id}: {item.status}
          {item.reason && ` (${item.reason})`}
        </p>
      ))}

      {results.length > 0 && (
        <>
          <p>
            <button
              type="button"
              className="btn btn-primary"
              onClick={importSelected}
              disabled={busy || selected.length === 0 || selected.length > MAX_SELECTED}
            >
              {busy ? "Working..." : `Import selected (${selected.length})`}
            </button>
          </p>
          <div className="grid">
            {results.map((movie) => (
              <label key={movie.tmdb_id} className="card">
                {movie.poster_path && <img src={movie.poster_path} alt="" />}
                <strong>
                  <input
                    type="checkbox"
                    checked={selected.includes(movie.tmdb_id)}
                    onChange={() => toggle(movie.tmdb_id)}
                  />{" "}
                  {movie.title}
                </strong>
                <span>{movie.release_date?.slice(0, 4)}</span>
              </label>
            ))}
          </div>
        </>
      )}
    </div>
  );
};

export default ImportMovies;
