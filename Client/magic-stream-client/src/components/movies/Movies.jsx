import Movie from "../movie/Movie";

const Movies = ({movies, message}) => {
  if (!movies?.length) return <p className="muted">{message}</p>;

  return (
    <div className="grid">
      {movies.map((movie) => (
        <Movie key={movie._id} movie={movie} />
      ))}
    </div>
  );
};

export default Movies;
