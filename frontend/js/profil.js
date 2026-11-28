auth.requireLogin();
ui.renderNav("profil");

const profileCard = document.getElementById("profileCard");

async function muatProfil() {
  ui.setLoading(profileCard, true);
  try {
    const res = await api.get("/auth/profile");
    const user = res.data;

    profileCard.innerHTML = `
      <table class="table">
        <tbody>
          <tr><th>Nama</th><td>${ui.escape(user.nama)}</td></tr>
          <tr><th>Email</th><td>${ui.escape(user.email)}</td></tr>
          <tr><th>Role</th><td><span class="badge ${user.role === "admin" ? "badge-danger" : "badge-info"}">${ui.escape(user.role)}</span></td></tr>
          <tr><th>Tanggal Bergabung</th><td>${ui.escape(ui.formatDate(user.created_at))}</td></tr>
        </tbody>
      </table>
      <div class="form-actions">
        <button type="button" class="btn btn-danger" id="btnLogout">Logout</button>
      </div>
    `;

    document.getElementById("btnLogout").addEventListener("click", () => auth.logout());
  } catch (err) {
    profileCard.innerHTML = '<p class="table-empty">Profil tidak dapat dimuat.</p>';
    ui.toast(err.message, "error");
  }
}

muatProfil();
