import {Navigate, Outlet} from "react-router-dom";
import useAuth from "../hook/useAuth";

const RequiredAdmin = () => {
  const {auth} = useAuth();

  return auth?.role === "ADMIN" ? <Outlet /> : <Navigate to="/" replace />;
};

export default RequiredAdmin;
