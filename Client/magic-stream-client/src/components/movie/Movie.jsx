import {Link} from "react-router-dom";

const Movie = ({movie}) => {
  const ranked = movie.ranking?.ranking_value !== 999;

  return (
    <Link to={`/movie/${movie.imdb_id}`} className="card">
      <img src={movie.poster_path} alt="" loading="lazy" />
      <strong>{movie.title}</strong>
      <span>{ranked ? movie.ranking?.ranking_name : "Not ranked yet"}</span>
    </Link>
  );
};

export default Movie;
