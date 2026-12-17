import {useState, useEffect} from "react";
import axiosClient from "../../api/axiosConfig";
import {useNavigate, Link} from "react-router-dom";
import Field from "../ui/Field";
import GenrePicker from "../ui/GenrePicker";

const Register = () => {
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [favouriteGenres, setFavouriteGenres] = useState([]);
  const [genres, setGenres] = useState([]);

  const [error, setError] = useState(null);
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError(null);

    if (password !== confirmPassword) {
      setError("Passwords do not match.");
      return;
    }

    setLoading(true);

    try {
      const payload = {
        first_name: firstName,
        last_name: lastName,
        email,
        password,
        favourite_genres: favouriteGenres,
      };
      const response = await axiosClient.post("/register", payload);
      if (response.data.error) {
        setError(response.data.error);
        return;
      }
      navigate("/login", {replace: true});
    } catch (err) {
      setError(err.response?.data?.error ?? "Registration failed. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const fetchGenres = async () => {
      try {
        const response = await axiosClient.get("/genres");
        setGenres(response.data);
      } catch (error) {
        console.error("Error fetching movie genres:", error);
      }
    };

    fetchGenres();
  }, []);

  const fields = [
    ["First name", "text", "given-name", firstName, setFirstName],
    ["Last name", "text", "family-name", lastName, setLastName],
    ["Email", "email", "email", email, setEmail],
    ["Password", "password", "new-password", password, setPassword],
    ["Confirm password", "password", "new-password", confirmPassword, setConfirmPassword],
  ];

  return (
    <div className="wrap narrow page">
      <h2>Create your account</h2>
      {error && <p className="notice notice-error">{error}</p>}
      <form onSubmit={handleSubmit}>
        {fields.map(([label, type, autoComplete, value, set]) => (
          <Field
            key={label}
            label={label}
            type={type}
            autoComplete={autoComplete}
            value={value}
            onChange={(e) => set(e.target.value)}
            required
          />
        ))}
        <GenrePicker
          label="Favourite genres"
          genres={genres}
          selected={favouriteGenres}
          onChange={setFavouriteGenres}
        />
        <button type="submit" className="btn btn-primary btn-block" disabled={loading}>
          {loading ? "Creating..." : "Register"}
        </button>
      </form>
      <p className="muted">
        Have an account? <Link to="/login">Sign in</Link>
      </p>
    </div>
  );
};

export default Register;
