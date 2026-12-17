import "./App.css";
import Home from "./components/home/Home";
import Recommended from "./components/recommended/Recommended";
import Review from "./components/review/Review";
import Header from "./components/header/Header";
import Register from "./components/register/Register";
import Login from "./components/login/Login";
import Layout from "./components/Layout";
import RequiredAuth from "./components/RequiredAuth";
import RequiredAdmin from "./components/RequiredAdmin";
import ImportMovies from "./components/admin/ImportMovies";
import EditMovie from "./components/admin/EditMovie";
import Footer from "./components/footer/Footer";
import axiosClient from "./api/axiosConfig";
import useAuth from "./hook/useAuth";

import {Route, Routes, useNavigate} from "react-router-dom";

function App() {
  const navigate = useNavigate();
  const { setAuth } = useAuth();

  const updateMovieReview = (imdb_id) => {
    navigate(`/review/${imdb_id}`);
  };

  const handleLogout = async () => {
    try {
      const response = await axiosClient.post("/logout");
      console.log(response.data);
      setAuth(null);
      localStorage.removeItem("user");
      console.log("User logged out");
    } catch (error) {
      console.error("Error logging out:", error);
    }
  };

  return (
    <>
      <Header handleLogout={handleLogout} />
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route
            index
            element={<Home updateMovieReview={updateMovieReview} />}
          ></Route>
          <Route path="/register" element={<Register />}></Route>
          <Route path="/login" element={<Login />}></Route>
          <Route element={<RequiredAuth />}>
            <Route path="/recommended" element={<Recommended />}></Route>
            <Route path="/review/:imdb_id" element={<Review />}></Route>
          </Route>
          <Route element={<RequiredAdmin />}>
            <Route path="/admin/import" element={<ImportMovies />}></Route>
            <Route path="/admin/movies/:imdb_id" element={<EditMovie />}></Route>
          </Route>
        </Route>
      </Routes>
      <Footer />
    </>
  );
}

export default App;
