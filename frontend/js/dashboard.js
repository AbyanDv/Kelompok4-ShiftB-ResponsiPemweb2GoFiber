auth.requireLogin();
ui.renderNav("dashboard");

const user = auth.getUser();
if (user) {
  document.getElementById("greeting").textContent = `Halo, ${user.nama} (${user.role})`;
}

const sumber = [
  { id: "totalDivisi", path: "/divisi" },
  { id: "totalPengurus", path: "/pengurus" },
  { id: "totalKegiatan", path: "/kegiatan" },
];

Promise.allSettled(sumber.map((item) => api.get(item.path, { limit: 1 }))).then((results) => {
  results.forEach((result, index) => {
    const el = document.getElementById(sumber[index].id);
    if (!el) return;
    if (result.status === "fulfilled" && result.value.meta) {
      el.textContent = result.value.meta.total;
    } else {
      el.textContent = "-";
    }
  });
});
