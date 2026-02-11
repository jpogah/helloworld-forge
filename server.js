const express = require('express');
const path = require('path');
const todosRouter = require('./routes/todos');

const app = express();
const PORT = process.env.PORT || 3000;

app.use(express.json());

// REST API routes
app.use('/v1/todos', todosRouter);

// Static file serving for the TODO web app
app.use('/app/todos', express.static(path.join(__dirname, 'web', 'todo')));

app.listen(PORT, () => {
  console.log(`Server running on http://localhost:${PORT}`);
  console.log(`TODO app available at http://localhost:${PORT}/app/todos`);
});

module.exports = app;
