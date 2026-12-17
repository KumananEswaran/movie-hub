import {useState} from "react";
import axiosClient from "../../api/axiosConfig";
import {useNavigate, Link, useLocation} from "react-router-dom";
import useAuth from "../../hook/useAuth";
import Field from "../ui/Field";

const Login = () => {
  const {setAuth} = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const [error, setError] = useState(null);
  const [loading, setLoading] = useState(false);
  const location = useLocation();
  const navigate = useNavigate();

  const from = location.state?.from?.pathname || "/";

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const response = await axiosClient.post("/login", {email, password});
      if (response.data.error) {
        setError(response.data.error);
        return;
      }
      setAuth(response.data);
      navigate(from, {replace: true});
    } catch (err) {
      console.error(err);
      setError(err.response?.data?.error ?? "Could not sign in");
    } finally {
      setLoading(false);
    }
  };
  return (
    <div className="wrap narrow page">
      <h2>Sign in</h2>
      <p className="muted">Welcome back.</p>
      {error && <p className="notice notice-error">{error}</p>}
      <form onSubmit={handleSubmit}>
        <Field
          label="Email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
          autoFocus
        />
        <Field
          label="Password"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
        <button type="submit" className="btn btn-primary btn-block" disabled={loading}>
          {loading ? "Signing in..." : "Sign in"}
        </button>
      </form>
      <p className="muted">
        New here? <Link to="/register">Create an account</Link>
      </p>
    </div>
  );
};

export default Login;
