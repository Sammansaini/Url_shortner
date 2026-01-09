import axios from "axios";

const API = axios.create({
  baseURL: "http://localhost:4000",
  headers: {
    "Content-Type": "application/json",
  },
});

export const createShortUrl = (url) => {
  return API.post("/shortUrl", { url });
};
