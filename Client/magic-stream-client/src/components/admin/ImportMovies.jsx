import {useState} from "react";
import {Alert, Button, Container, Form} from "react-bootstrap";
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
    <Container className="py-4">
      <h2 className="mb-3">Import from TMDB</h2>
      <Form onSubmit={search} className="d-flex gap-2 mb-3">
        <Form.Control
          aria-label="Movie title"
          placeholder="Search by title"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          required
        />
        <Button type="submit" disabled={busy}>
          Search
        </Button>
      </Form>

      {error && <Alert variant="warning">{error}</Alert>}
      {report.map((item) => (
        <Alert
          key={item.tmdb_id}
          variant={item.status === "imported" ? "success" : "secondary"}
          className="py-2"
        >
          {item.title || item.tmdb_id}: {item.status}
          {item.reason && ` (${item.reason})`}
        </Alert>
      ))}

      {results.length > 0 && (
        <>
          <Button
            variant="success"
            className="mb-3"
            onClick={importSelected}
            disabled={
              busy || selected.length === 0 || selected.length > MAX_SELECTED
            }
          >
            {busy ? "Working..." : `Import selected (${selected.length})`}
          </Button>
          <div className="row">
            {results.map((movie) => (
              <label key={movie.tmdb_id} className="col-6 col-md-3 mb-4">
                {movie.poster_path && (
                  <img
                    src={movie.poster_path}
                    alt=""
                    className="img-fluid rounded mb-2"
                  />
                )}
                <Form.Check
                  type="checkbox"
                  checked={selected.includes(movie.tmdb_id)}
                  onChange={() => toggle(movie.tmdb_id)}
                  label={`${movie.title} (${movie.release_date?.slice(0, 4) || "?"})`}
                />
              </label>
            ))}
          </div>
        </>
      )}
    </Container>
  );
};

export default ImportMovies;
