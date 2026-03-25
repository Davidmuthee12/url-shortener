export async function shortenURL(originalURL) {
  try {
    const response = await fetch("http://localhost:8080/shorten", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ original_url: originalURL }),
    });
    if (!response.ok) {
      return { error: `HTTP ${response.status}: ${response.statusText}` };
    }
    const data = await response.json();
    return data;
  } catch (err) {
    return { error: err.message || err.toString() };
  }
}
