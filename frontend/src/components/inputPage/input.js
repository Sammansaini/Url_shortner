import { useState } from "react";
import { createShortUrl } from "../../services/api";
import "./input.css";

function Input() {
  const [url, setUrl] = useState("");
  const [shortUrl, setShortUrl] = useState("");
  const [copied, setCopied] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();

    try {
      const res = await createShortUrl(url);
      setShortUrl(res.data.shortUrl);
      setUrl(""); // clear input
      setCopied(false);
    } catch (err) {
      console.error("Backend error:", err);
    }
  };

  const handlePaste = async () => {
    const text = await navigator.clipboard.readText();
    setUrl(text);
  };

  const handleCopy = async () => {
    await navigator.clipboard.writeText(
      `http://localhost:4000/redirect/${shortUrl}`
    );
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="page">
      <h1 className="page-title">Welcome to the URL Shortener App</h1>

      <div className="container">
        <h2 className="heading">Shorten Your URL</h2>

        <form className="form" onSubmit={handleSubmit}>
          <div className="input-row">
            <input
              type="url"
              placeholder="Enter long URL"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              required
            />

            <button
              type="button"
              className="paste-btn"
              onClick={handlePaste}
            >
              Paste
            </button>
          </div>

          <button type="submit" className="shorten-btn">
            Shorten URL
          </button>
        </form>

        {shortUrl && (
          <div className="result">
            <p className="link">
              http://localhost:4000/redirect/{shortUrl}
            </p>

            <button
              className={`copy-btn ${copied ? "copied" : ""}`}
              onClick={handleCopy}
            >
              {copied ? "Copied ✅" : "Copy Link"}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}

export default Input;
