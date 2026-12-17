import {useEffect, useState} from "react";
import {Link} from "react-router-dom";
import axiosClient from "../../api/axiosConfig";

const Hero = () => {
  const [movie, setMovie] = useState(null);

  useEffect(() => {
    axiosClient
      .get("/movies", {params: {limit: 100}})
      .then(({data}) => {
        const best = data
          .filter((m) => m.backdrop_path)
          .sort((a, b) => a.ranking.ranking_value - b.ranking.ranking_value);
        setMovie(best[0] ?? null);
      })
      .catch((error) => console.error("Error fetching featured movie:", error));
  }, []);

  if (!movie) return null;

  return (
    <section
      className="hero"
      style={{backgroundImage: `url("${movie.backdrop_path}")`}}
    >
      <div className="hero-text">
        <h1>{movie.title}</h1>
        <p className="muted">
          {movie.genre.map((g) => g.genre_name).join(" · ")}
          {movie.ranking.ranking_value !== 999 &&
            ` · ${movie.ranking.ranking_name}`}
        </p>
        <Link to={`/movie/${movie.imdb_id}`} className="btn btn-primary">
          Watch trailer
        </Link>
      </div>
    </section>
  );
};

export default Hero;
