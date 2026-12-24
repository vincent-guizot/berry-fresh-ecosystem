const express = require('express');
const cors = require('cors');
const morgan = require('morgan');
require('dotenv').config();

const { connectDB } = require('./config/db');
const { HEADER_REQUEST_ID, ERROR_CODES } = require('./constants');
const { requestIdMiddleware, sendError } = require('./common/contract');
const {
  trackingMiddleware,
  healthHandler,
  versionHandler,
  publicHandler,
  monitoringHandler,
  activitiesHandler,
} = require('./observability');
const { registerDocsRoutes } = require('./docs/openapi');
const articleRoutes = require('./routes/articleRoutes');
const categoryRoutes = require('./routes/categoryRoutes');

const app = express();
const PORT = process.env.PORT || 5000;

// Connect to MongoDB (non-blocking)
connectDB();

// Middleware
app.use(requestIdMiddleware);
app.use(trackingMiddleware);
app.use(cors({
  origin: '*',
  methods: ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS'],
  allowedHeaders: ['Content-Type', 'Authorization', HEADER_REQUEST_ID],
  exposedHeaders: [HEADER_REQUEST_ID],
}));
app.use(morgan('dev'));
app.use(express.json());
app.use(express.urlencoded({ extended: true }));

// OpenAPI / Swagger UI
registerDocsRoutes(app);

// Observability Routes
app.get('/health', healthHandler);
app.get('/api/health', healthHandler);
app.get('/version', versionHandler);
app.get('/public', publicHandler);
app.get('/monitoring', monitoringHandler);
app.get('/activities', activitiesHandler);

// API Routes
app.use('/api/articles', articleRoutes);
app.use('/api/categories', categoryRoutes);

// Root Welcome
app.get('/', publicHandler);

// 404 Handler
app.use((req, res) => {
  return sendError(req, res, 404, ERROR_CODES.NOT_FOUND, 'Endpoint not found');
});

// Global Error Handler
app.use((err, req, res, next) => {
  console.error('[Error]', err.stack);
  return sendError(req, res, 500, ERROR_CODES.INTERNAL_ERROR, err.message || 'Internal Server Error');
});

// Start listening
if (process.env.NODE_ENV !== 'test') {
  app.listen(PORT, () => {
    console.log(`🍓 Berry Fresh Articles API is running on http://localhost:${PORT}`);
    console.log(`📘 Swagger UI: http://localhost:${PORT}/api/docs`);
    console.log(`📡 Endpoints: http://localhost:${PORT}/api/articles`);
  });
}

module.exports = app;
