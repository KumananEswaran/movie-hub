import {useEffect, useState} from "react";
import useAxiosPrivate from "../../hook/useAxiosPrivate";
import Movies from "../movies/Movies";
import Spinner from "../spinner/Spinner";

const Recommended = () => {
  const [movies, setMovies] = useState(null);
  const [message, setMessage] = useState("");
  const axiosPrivate = useAxiosPrivate();

  useEffect(() => {
    axiosPrivate
      .get("/recommendedmovies")
      .then(({data}) => {
        setMovies(data);
        setMessage("No recommendations for your genres yet");
      })
      .catch((error) => {
        console.error("Error fetching recommended movies:", error);
        setMovies([]);
        setMessage("Could not load recommendations");
      });
  }, [axiosPrivate]);

  if (!movies) return <Spinner />;

  return (
    <div className="wrap page">
      <h2>Recommended for you</h2>
      <Movies movies={movies} message={message} />
    </div>
  );
};

export default Recommended;
