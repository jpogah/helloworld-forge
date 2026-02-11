const API_BASE = '/v1/todos';

// --- API Client ---

async function apiRequest(path, options = {}) {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (res.status === 204) return null;
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Request failed' }));
    throw new Error(err.error || 'Request failed');
  }
  return res.json();
}

const api = {
  list: (params = {}) => {
    const qs = new URLSearchParams(params).toString();
    return apiRequest(qs ? `?${qs}` : '');
  },
  create: (todo) => apiRequest('', { method: 'POST', body: JSON.stringify(todo) }),
  update: (id, data) => apiRequest(`/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  delete: (id) => apiRequest(`/${id}`, { method: 'DELETE' }),
};

// --- State ---

let currentFilter = 'all';
let currentSort = 'createdAt';

// --- DOM References ---

const todoForm = document.getElementById('todo-form');
const titleInput = document.getElementById('title');
const descriptionInput = document.getElementById('description');
const prioritySelect = document.getElementById('priority');
const dueDateInput = document.getElementById('dueDate');
const todoList = document.getElementById('todo-list');
const emptyState = document.getElementById('empty-state');
const sortSelect = document.getElementById('sort-select');
const formSubmitBtn = document.getElementById('form-submit-btn');

// --- Rendering ---

function formatDate(dateStr) {
  if (!dateStr) return '';
  const d = new Date(dateStr + 'T00:00:00');
  return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
}

function isOverdue(dateStr) {
  if (!dateStr) return false;
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  return new Date(dateStr + 'T00:00:00') < today;
}

function renderTodo(todo) {
  const li = document.createElement('li');
  li.className = `todo-item priority-${todo.priority}${todo.completed ? ' completed' : ''}`;
  li.dataset.id = todo.id;

  const dueDateHtml = todo.dueDate
    ? `<span class="due-date ${isOverdue(todo.dueDate) && !todo.completed ? 'overdue' : ''}">Due: ${formatDate(todo.dueDate)}</span>`
    : '';

  li.innerHTML = `
    <input type="checkbox" class="todo-checkbox" ${todo.completed ? 'checked' : ''}>
    <div class="todo-content">
      <div class="todo-title">${escapeHtml(todo.title)}</div>
      ${todo.description ? `<div class="todo-description">${escapeHtml(todo.description)}</div>` : ''}
      <div class="todo-meta">
        <span class="priority-badge ${todo.priority}">${todo.priority}</span>
        ${dueDateHtml}
      </div>
    </div>
    <div class="edit-form">
      <div class="edit-row">
        <input type="text" class="edit-title" value="${escapeAttr(todo.title)}">
      </div>
      <div class="edit-row">
        <input type="text" class="edit-description" value="${escapeAttr(todo.description || '')}" placeholder="Description">
        <select class="edit-priority">
          <option value="low" ${todo.priority === 'low' ? 'selected' : ''}>Low</option>
          <option value="medium" ${todo.priority === 'medium' ? 'selected' : ''}>Medium</option>
          <option value="high" ${todo.priority === 'high' ? 'selected' : ''}>High</option>
        </select>
        <input type="date" class="edit-due-date" value="${todo.dueDate || ''}">
      </div>
      <div class="edit-actions">
        <button type="button" class="save-btn">Save</button>
        <button type="button" class="cancel-btn">Cancel</button>
      </div>
    </div>
    <div class="todo-actions">
      <button type="button" class="edit-btn">Edit</button>
      <button type="button" class="delete-btn">Delete</button>
    </div>
  `;

  // Event: toggle completion
  li.querySelector('.todo-checkbox').addEventListener('change', async (e) => {
    await api.update(todo.id, { completed: e.target.checked });
    loadTodos();
  });

  // Event: delete
  li.querySelector('.delete-btn').addEventListener('click', async () => {
    await api.delete(todo.id);
    loadTodos();
  });

  // Event: enter edit mode
  li.querySelector('.edit-btn').addEventListener('click', () => {
    li.classList.add('editing');
    li.querySelector('.edit-title').focus();
  });

  // Event: cancel edit
  li.querySelector('.cancel-btn').addEventListener('click', () => {
    li.classList.remove('editing');
  });

  // Event: save edit
  li.querySelector('.save-btn').addEventListener('click', async () => {
    const title = li.querySelector('.edit-title').value.trim();
    if (!title) return;
    await api.update(todo.id, {
      title,
      description: li.querySelector('.edit-description').value.trim(),
      priority: li.querySelector('.edit-priority').value,
      dueDate: li.querySelector('.edit-due-date').value || null,
    });
    loadTodos();
  });

  return li;
}

function escapeHtml(str) {
  const div = document.createElement('div');
  div.textContent = str;
  return div.innerHTML;
}

function escapeAttr(str) {
  return str.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

async function loadTodos() {
  const params = {};
  if (currentFilter !== 'all') params.status = currentFilter;
  params.sort = currentSort;

  const todos = await api.list(params);
  todoList.innerHTML = '';
  todos.forEach((todo) => todoList.appendChild(renderTodo(todo)));
  emptyState.classList.toggle('hidden', todos.length > 0);
}

// --- Events ---

todoForm.addEventListener('submit', async (e) => {
  e.preventDefault();
  const title = titleInput.value.trim();
  if (!title) return;

  await api.create({
    title,
    description: descriptionInput.value.trim(),
    priority: prioritySelect.value,
    dueDate: dueDateInput.value || null,
  });

  todoForm.reset();
  prioritySelect.value = 'medium';
  loadTodos();
});

document.querySelector('.filters').addEventListener('click', (e) => {
  const btn = e.target.closest('.filter-btn');
  if (!btn) return;
  document.querySelectorAll('.filter-btn').forEach((b) => b.classList.remove('active'));
  btn.classList.add('active');
  currentFilter = btn.dataset.filter;
  loadTodos();
});

sortSelect.addEventListener('change', () => {
  currentSort = sortSelect.value;
  loadTodos();
});

// --- Init ---

loadTodos();
