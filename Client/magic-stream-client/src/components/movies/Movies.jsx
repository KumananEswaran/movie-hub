import Movie from "../movie/Movie";

const Movies = ({movies, updateMovieReview, onEdit, onDelete, message}) => {
  return (
    <div className="containers mt-4">
      <div className="row">
        {movies && movies.length > 0 ? (
          movies.map((movie) => (
            <Movie
              key={movie._id}
              updateMovieReview={updateMovieReview}
              movie={movie}
              onEdit={onEdit}
              onDelete={onDelete}
            />
          ))
        ) : (
          <h2>{message}</h2>
        )}
      </div>
    </div>
  );
};

export default Movies;
