if (auth.isLoggedIn()) {
  location.href = "index.html";
}

const loginForm = document.getElementById("loginForm");
const loginBtn = document.getElementById("loginBtn");

loginForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  ui.clearFieldErrors(loginForm);
  ui.setButtonLoading(loginBtn, true);

  try {
    const res = await api.post("/auth/login", {
      email: loginForm.email.value.trim(),
      password: loginForm.password.value,
    });
    auth.saveSession(res.data);
    location.href = "index.html";
  } catch (err) {
    ui.toast(err.message, "error");
    if (err.errors) ui.showFieldErrors(loginForm, err.errors);
  } finally {
    ui.setButtonLoading(loginBtn, false);
  }
});
