import Button from "react-bootstrap/Button";

const Movie = ({movie, updateMovieReview, onEdit, onDelete}) => {
  return (
    <div className="col-md-4 mb-4">
      <div className="card h-100 shadow-sm">
        <div style={{position: "relative"}}>
          <img
            src={movie.poster_path}
            alt={movie.title}
            className="card-img-top"
            style={{objectFit: "contain", height: "250px", width: "100%"}}
          />
        </div>
        <div className="card-body d-flex flex-column">
          <h5 className="card-title">{movie.title}</h5>
          <p className="card-text mb-2">{movie.imdb_id}</p>
        </div>
        {movie.ranking?.ranking_name && (
          <span className="badge bg-dark m-3 p-2" style={{fontSize: "1rem"}}>
            {movie.ranking.ranking_name}
          </span>
        )}
        {movie.youtube_id && (
          <Button
            variant="dark"
            className="mx-3 mt-2"
            href={`https://www.youtube.com/watch?v=${encodeURIComponent(movie.youtube_id)}`}
            target="_blank"
            rel="noreferrer"
          >
            Watch trailer
          </Button>
        )}
        {updateMovieReview && (
          <Button
            variant="outline-info"
            onClick={(e) => {
              e.preventDefault();
              updateMovieReview(movie.imdb_id);
            }}
            className="m-3"
          >
            Review
          </Button>
        )}
        {onEdit && onDelete && (
          <div className="d-flex gap-2 mx-3 mb-3">
            <Button
              variant="outline-secondary"
              className="flex-fill"
              onClick={() => onEdit(movie)}
            >
              Edit
            </Button>
            <Button
              variant="outline-danger"
              className="flex-fill"
              onClick={() => onDelete(movie)}
            >
              Delete
            </Button>
          </div>
        )}
      </div>
    </div>
  );
};

export default Movie;
