const tasksEl = document.getElementById("tasks");
const formEl = document.getElementById("task-form");

const statusLabels = {
  todo: "К выполнению",
  in_progress: "В работе",
  done: "Готово",
};

async function loadTasks() {
  const res = await fetch("/api/tasks");
  const tasks = await res.json();
  renderTasks(tasks);
}

function renderTasks(tasks) {
  tasksEl.innerHTML = "";
  if (!tasks.length) {
    tasksEl.innerHTML = "<p>Пока нет задач.</p>";
    return;
  }

  tasks.forEach((t) => {
    const item = document.createElement("article");
    item.className = "task";

    item.innerHTML = `
      <h3>${escapeHtml(t.title)}</h3>
      <p>${escapeHtml(t.description || "")}</p>
      <div class="row">
        <span class="badge">${statusLabels[t.status] || t.status}</span>
        <small>${new Date(t.created_at).toLocaleString()}</small>
      </div>
      <div class="actions">
        <select data-role="status">
          <option value="todo" ${t.status === "todo" ? "selected" : ""}>К выполнению</option>
          <option value="in_progress" ${t.status === "in_progress" ? "selected" : ""}>В работе</option>
          <option value="done" ${t.status === "done" ? "selected" : ""}>Готово</option>
        </select>
        <button data-role="save">Сохранить</button>
        <button class="danger" data-role="delete">Удалить</button>
      </div>
    `;

    item.querySelector('[data-role="save"]').addEventListener("click", async () => {
      const status = item.querySelector('[data-role="status"]').value;
      await fetch(`/api/tasks/${t.id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          title: t.title,
          description: t.description,
          status,
        }),
      });
      await loadTasks();
    });

    item.querySelector('[data-role="delete"]').addEventListener("click", async () => {
      await fetch(`/api/tasks/${t.id}`, { method: "DELETE" });
      await loadTasks();
    });

    tasksEl.appendChild(item);
  });
}

formEl.addEventListener("submit", async (e) => {
  e.preventDefault();

  const title = document.getElementById("title").value;
  const description = document.getElementById("description").value;
  const status = document.getElementById("status").value;

  await fetch("/api/tasks", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ title, description, status }),
  });

  formEl.reset();
  await loadTasks();
});

function escapeHtml(value) {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#039;");
}

loadTasks();
