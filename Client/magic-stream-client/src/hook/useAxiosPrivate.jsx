import {useMemo} from "react";
import axios from "axios";

import useAuth from "./useAuth";

const apiUrl = import.meta.env.VITE_API_BASE_URL;

// Refresh state lives outside React so it survives re-renders and is shared
// by every component using the hook (only one /refresh call at a time).
let isRefreshing = false;
let failedQueue = [];

// Helper to process queued requests after token refresh
const processQueue = (error) => {
  failedQueue.forEach((prom) => {
    if (error) {
      prom.reject(error);
    } else {
      prom.resolve();
    }
  });

  failedQueue = [];
};

const createAxiosPrivate = (setAuth) => {
  const axiosAuth = axios.create({
    baseURL: apiUrl,
    withCredentials: true, // important for HTTP-only cookies
  });

  axiosAuth.interceptors.response.use(
    (response) => response,
    async (error) => {
      console.log("⚠ Interceptor caught error:", error);
      const originalRequest = error.config;

      // Not a 401 (or no response at all, e.g. network error), or already retried
      if (error.response?.status !== 401 || originalRequest._retry) {
        return Promise.reject(error);
      }

      if (originalRequest.url.includes("/refresh")) {
        //edge case where the refresh token is invalid or expired
        console.error("❌ Refresh token has expired or is invalid.");
        return Promise.reject(error); // fail directly, no retry
      }

      originalRequest._retry = true;

      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({resolve, reject});
        }).then(() => axiosAuth(originalRequest));
      }

      isRefreshing = true;

      try {
        await axiosAuth.post("/refresh");
        processQueue(null);
      } catch (refreshError) {
        processQueue(refreshError);

        localStorage.removeItem("user");
        setAuth(null); // Clear auth state
        throw refreshError; // fail the original promise chain
      } finally {
        isRefreshing = false;
      }

      return axiosAuth(originalRequest);
    },
  );

  return axiosAuth;
};

const useAxiosPrivate = () => {
  const {setAuth} = useAuth();

  // Same instance (with its interceptor) on every render
  return useMemo(() => createAxiosPrivate(setAuth), [setAuth]);
};

export default useAxiosPrivate;
