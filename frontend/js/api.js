class ApiError extends Error {
  constructor(status, message, errors) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.errors = errors || null;
  }
}

const TOKEN_KEY = "simorg_token";
const USER_KEY = "simorg_user";

function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

function clearSession() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

function isAuthPath(path) {
  return path.startsWith("/auth/login") || path.startsWith("/auth/register");
}

function buildUrl(path, params) {
  const base = window.APP_CONFIG.API_URL.replace(/\/+$/, "");
  const url = new URL(base + (path.startsWith("/") ? path : "/" + path));

  if (params) {
    Object.entries(params).forEach(([key, value]) => {
      if (value === undefined || value === null || value === "") return;
      url.searchParams.append(key, value);
    });
  }

  return url.toString();
}

async function request(method, path, options = {}) {
  const headers = { "Content-Type": "application/json" };
  const token = getToken();
  if (token) headers.Authorization = "Bearer " + token;

  const init = { method, headers };
  if (options.body !== undefined) init.body = JSON.stringify(options.body);

  let res;
  try {
    res = await fetch(buildUrl(path, options.params), init);
  } catch (err) {
    throw new ApiError(0, "Tidak dapat terhubung ke server", null);
  }

  let body = {};
  try {
    body = await res.json();
  } catch (err) {
    body = {};
  }

  if (!res.ok) {
    if (res.status === 401 && !isAuthPath(path)) {
      clearSession();
      location.href = "login.html";
    }
    throw new ApiError(
      res.status,
      body.message || "Terjadi kesalahan pada server",
      body.errors || null
    );
  }

  return body;
}

window.api = {
  get(path, params) {
    return request("GET", path, { params });
  },
  post(path, body) {
    return request("POST", path, { body });
  },
  put(path, body) {
    return request("PUT", path, { body });
  },
  delete(path) {
    return request("DELETE", path);
  },
};
