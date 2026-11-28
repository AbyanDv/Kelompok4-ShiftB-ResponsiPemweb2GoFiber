if (auth.isLoggedIn()) {
  location.href = "index.html";
}

const registerForm = document.getElementById("registerForm");
const registerBtn = document.getElementById("registerBtn");

registerForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  ui.clearFieldErrors(registerForm);

  const password = registerForm.password.value;
  const konfirmasi = registerForm.konfirmasi_password.value;
  if (password !== konfirmasi) {
    ui.showFieldErrors(registerForm, {
      konfirmasi_password: "Konfirmasi password tidak sama",
    });
    return;
  }

  ui.setButtonLoading(registerBtn, true);

  try {
    await api.post("/auth/register", {
      nama: registerForm.nama.value.trim(),
      email: registerForm.email.value.trim(),
      password,
    });
    ui.toast("Registrasi berhasil", "success");
    setTimeout(() => {
      location.href = "login.html";
    }, 800);
  } catch (err) {
    ui.toast(err.message, "error");
    if (err.errors) ui.showFieldErrors(registerForm, err.errors);
  } finally {
    ui.setButtonLoading(registerBtn, false);
  }
});
