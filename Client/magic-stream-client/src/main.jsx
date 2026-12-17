import {StrictMode} from "react";
import {createRoot} from "react-dom/client";
import "./index.css";
import "@fontsource-variable/geist";
import "@fontsource-variable/bricolage-grotesque";
import App from "./App.jsx";
import {BrowserRouter, Routes, Route} from "react-router-dom";
import {AuthProvider} from "./context/AuthProvider.jsx";

createRoot(document.getElementById("root")).render(
  <StrictMode>
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/*" element={<App />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  </StrictMode>,
);
