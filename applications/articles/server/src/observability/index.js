const { SERVICE_NAME, APP_VERSION } = require('../constants');
const { getDbStatus } = require('../config/db');
const { buildPagination, sendSuccess } = require('../common/contract');

const startedAt = Date.now();
const maxLogs = 100;
const activities = [];
let totalRequests = 0;
let errorRequests = 0;

function trackingMiddleware(req, res, next) {
  const start = Date.now();
  res.on('finish', () => {
    totalRequests += 1;
    if (res.statusCode >= 400) errorRequests += 1;
    activities.unshift({
      requestId: req.requestId,
      method: req.method,
      path: req.originalUrl,
      status: res.statusCode,
      durationMs: Date.now() - start,
      timestamp: new Date().toISOString(),
    });
    if (activities.length > maxLogs) activities.length = maxLogs;
  });
  next();
}

function healthHandler(req, res) {
  return sendSuccess(req, res, 200, 'Service is healthy', {
    status: 'healthy',
    service: SERVICE_NAME,
    version: APP_VERSION,
    mongodbConnected: getDbStatus(),
    uptimeSeconds: Math.floor((Date.now() - startedAt) / 1000),
    timestamp: new Date().toISOString(),
  });
}

function versionHandler(req, res) {
  return sendSuccess(req, res, 200, 'Version retrieved successfully', {
    service: SERVICE_NAME,
    version: APP_VERSION,
    nodeVersion: process.version,
  });
}

function publicHandler(req, res) {
  return sendSuccess(req, res, 200, 'Public service metadata retrieved successfully', {
    name: 'Berry Fresh Knowledge & Articles API',
    service: SERVICE_NAME,
    version: APP_VERSION,
    docsUrl: '/api/docs',
    openapiUrl: '/api/docs.json',
    endpoints: {
      health: '/health',
      articles: '/api/articles',
      categories: '/api/categories',
    },
  });
}

function monitoringHandler(req, res) {
  const mem = process.memoryUsage();
  return sendSuccess(req, res, 200, 'Monitoring metrics retrieved successfully', {
    service: SERVICE_NAME,
    mongodbConnected: getDbStatus(),
    uptimeSeconds: Math.floor((Date.now() - startedAt) / 1000),
    requests: {
      total: totalRequests,
      errors: errorRequests,
    },
    memory: {
      rssMB: Number((mem.rss / (1024 * 1024)).toFixed(2)),
      heapUsedMB: Number((mem.heapUsed / (1024 * 1024)).toFixed(2)),
    },
    timestamp: new Date().toISOString(),
  });
}

function activitiesHandler(req, res) {
  return sendSuccess(req, res, 200, 'Recent activities retrieved successfully', activities, {
    pagination: buildPagination(1, maxLogs, activities.length),
  });
}

module.exports = {
  trackingMiddleware,
  healthHandler,
  versionHandler,
  publicHandler,
  monitoringHandler,
  activitiesHandler,
};
