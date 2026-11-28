window.auth = {
  getToken() {
    return localStorage.getItem("simorg_token");
  },

  getUser() {
    const raw = localStorage.getItem("simorg_user");
    if (!raw) return null;
    try {
      return JSON.parse(raw);
    } catch (err) {
      return null;
    }
  },

  isLoggedIn() {
    return Boolean(this.getToken());
  },

  isAdmin() {
    const user = this.getUser();
    return Boolean(user && user.role === "admin");
  },

  requireLogin() {
    if (!this.isLoggedIn()) {
      location.href = "login.html";
      return false;
    }
    return true;
  },

  saveSession(loginData) {
    localStorage.setItem("simorg_token", loginData.token);
    localStorage.setItem("simorg_user", JSON.stringify(loginData.user));
  },

  async logout() {
    try {
      await api.post("/auth/logout", {});
    } catch (err) {
      // Logout tetap dilanjutkan walau server tidak dapat dihubungi.
    }
    localStorage.removeItem("simorg_token");
    localStorage.removeItem("simorg_user");
    location.href = "login.html";
  },
};
