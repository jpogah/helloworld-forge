const express = require('express');
const { v4: uuidv4 } = require('uuid');

const router = express.Router();

// In-memory store
const todos = new Map();

// GET /v1/todos - List all todos (supports ?status, ?priority, ?sort query params)
router.get('/', (req, res) => {
  let results = Array.from(todos.values());

  if (req.query.status === 'completed') {
    results = results.filter(t => t.completed);
  } else if (req.query.status === 'active') {
    results = results.filter(t => !t.completed);
  }

  if (req.query.priority) {
    results = results.filter(t => t.priority === req.query.priority);
  }

  const sortField = req.query.sort || 'createdAt';
  const sortOrder = req.query.order === 'asc' ? 1 : -1;
  results.sort((a, b) => {
    if (sortField === 'priority') {
      const order = { high: 3, medium: 2, low: 1 };
      return (order[b.priority] - order[a.priority]) * sortOrder;
    }
    if (sortField === 'dueDate') {
      const aDate = a.dueDate || '';
      const bDate = b.dueDate || '';
      return aDate.localeCompare(bDate) * sortOrder;
    }
    return (new Date(b[sortField]) - new Date(a[sortField])) * sortOrder;
  });

  res.json(results);
});

// GET /v1/todos/:id - Get a single todo
router.get('/:id', (req, res) => {
  const todo = todos.get(req.params.id);
  if (!todo) return res.status(404).json({ error: 'Todo not found' });
  res.json(todo);
});

// POST /v1/todos - Create a new todo
router.post('/', (req, res) => {
  const { title, description, priority, dueDate } = req.body;
  if (!title || !title.trim()) {
    return res.status(400).json({ error: 'Title is required' });
  }

  const todo = {
    id: uuidv4(),
    title: title.trim(),
    description: (description || '').trim(),
    priority: ['low', 'medium', 'high'].includes(priority) ? priority : 'medium',
    dueDate: dueDate || null,
    completed: false,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
  };

  todos.set(todo.id, todo);
  res.status(201).json(todo);
});

// PUT /v1/todos/:id - Update a todo
router.put('/:id', (req, res) => {
  const todo = todos.get(req.params.id);
  if (!todo) return res.status(404).json({ error: 'Todo not found' });

  const { title, description, priority, dueDate, completed } = req.body;

  if (title !== undefined) todo.title = title.trim();
  if (description !== undefined) todo.description = description.trim();
  if (priority !== undefined && ['low', 'medium', 'high'].includes(priority)) {
    todo.priority = priority;
  }
  if (dueDate !== undefined) todo.dueDate = dueDate || null;
  if (completed !== undefined) todo.completed = Boolean(completed);
  todo.updatedAt = new Date().toISOString();

  todos.set(todo.id, todo);
  res.json(todo);
});

// DELETE /v1/todos/:id - Delete a todo
router.delete('/:id', (req, res) => {
  if (!todos.has(req.params.id)) {
    return res.status(404).json({ error: 'Todo not found' });
  }
  todos.delete(req.params.id);
  res.status(204).send();
});

module.exports = router;
