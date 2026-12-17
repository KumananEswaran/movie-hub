import {useState} from "react";
import {Link, NavLink, useLocation} from "react-router-dom";
import useAuth from "../../hook/useAuth";

const Header = ({handleLogout}) => {
  const {auth} = useAuth();
  const {pathname} = useLocation();
  // Remembering where the menu was opened closes it after navigating.
  const [openedAt, setOpenedAt] = useState(null);
  const open = openedAt === pathname;

  return (
    <header className="wrap nav">
      <Link to="/" className="brand">
        Magic Stream
      </Link>
      <button
        type="button"
        className="btn nav-toggle"
        aria-expanded={open}
        aria-controls="main-menu"
        onClick={() => setOpenedAt(open ? null : pathname)}
      >
        Menu
      </button>
      <nav id="main-menu" className={`nav-menu ${open ? "open" : ""}`}>
        <NavLink to="/" className="nav-link" end>
          Home
        </NavLink>
        <NavLink to="/recommended" className="nav-link">
          Recommended
        </NavLink>
        {auth?.role === "ADMIN" && (
          <NavLink to="/admin/import" className="nav-link">
            Import
          </NavLink>
        )}
        <div className="row nav-end">
          {auth ? (
            <>
              <span className="muted">Hello, {auth.first_name}</span>
              <button type="button" className="btn" onClick={handleLogout}>
                Sign out
              </button>
            </>
          ) : (
            <>
              <Link to="/login" className="btn">
                Sign in
              </Link>
              <Link to="/register" className="btn btn-primary">
                Register
              </Link>
            </>
          )}
        </div>
      </nav>
    </header>
  );
};

export default Header;
