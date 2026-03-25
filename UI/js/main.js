import { shortenURL } from "./api/index.js";

document.addEventListener("DOMContentLoaded", () => {
  const form = document.getElementById("shorten-form");
  if (!form) {
    console.error("Form with id 'shorten-form' not found.");
    return;
  }
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const originalURL = document.getElementById("original-url").value;
    const resultContainer = document.getElementById("result");
    try {
      const result = await shortenURL(originalURL);
      console.log("ShortenURL result:", result);
      if (result.short_url) {
        resultContainer.innerHTML = `<a href="${result.short_url}" target="_blank">${result.short_url}</a>`;
      } else {
        resultContainer.innerHTML = `<span class="error">Error: ${
          result.error || JSON.stringify(result)
        }</span>`;
      }
    } catch (err) {
      resultContainer.innerHTML = `<span class="error">JS error: ${err.message || err.toString()}</span>`;
      console.error("Error in submit handler:", err);
    }
  });
});
