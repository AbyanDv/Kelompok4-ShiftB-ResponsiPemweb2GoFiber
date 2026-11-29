auth.requireLogin();
ui.renderNav("profil");

const profileCard = document.getElementById("profileCard");

async function muatProfil() {
  ui.setLoading(profileCard, true);
  try {
    const res = await api.get("/auth/profile");
    const user = res.data;
    const inisial = String(user.nama || "")
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((bagian) => bagian[0])
      .join("")
      .toUpperCase();

    profileCard.innerHTML = `
      <div class="profile-head">
        <span class="profile-avatar" aria-hidden="true">${ui.escape(inisial)}</span>
        <div class="profile-ident">
          <strong>${ui.escape(user.nama)}</strong>
          <span>${ui.escape(user.email).replace("@", "<wbr>@")}</span>
        </div>
      </div>
      <table class="table table-profile">
        <tbody>
          <tr><th scope="row">Role</th><td><span class="badge ${user.role === "admin" ? "badge-danger" : "badge-info"}">${ui.escape(user.role)}</span></td></tr>
          <tr><th scope="row">Tanggal Bergabung</th><td class="cell-nowrap">${ui.escape(ui.formatDate(user.created_at))}</td></tr>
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
