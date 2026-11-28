const isLocal = ["localhost", "127.0.0.1"].includes(location.hostname);

window.APP_CONFIG = {
  API_URL: isLocal
    ? "http://localhost:8080/api"
    : "https://GANTI-DENGAN-URL-API-PRODUKSI/api",
};
