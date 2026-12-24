const crypto = require('crypto');
const { HEADER_REQUEST_ID, DEFAULT_PAGE, DEFAULT_LIMIT, MAX_LIMIT, ERROR_CODES } = require('../constants');

function requestIdMiddleware(req, res, next) {
  const incoming = String(req.get(HEADER_REQUEST_ID) || '').trim();
  const requestId = incoming && incoming.length <= 128 ? incoming : crypto.randomUUID();
  req.requestId = requestId;
  res.setHeader(HEADER_REQUEST_ID, requestId);
  next();
}

function buildPagination(page = DEFAULT_PAGE, limit = DEFAULT_LIMIT, total = 0) {
  const safeLimit = Math.min(Math.max(Number(limit) || DEFAULT_LIMIT, 1), MAX_LIMIT);
  const safePage = Math.max(Number(page) || DEFAULT_PAGE, 1);
  const safeTotal = Math.max(Number(total) || 0, 0);
  const totalPages = safeTotal > 0 ? Math.ceil(safeTotal / safeLimit) : 0;
  return {
    page: safePage,
    limit: safeLimit,
    total: safeTotal,
    totalPages,
    hasNextPage: totalPages > 0 && safePage < totalPages,
    hasPrevPage: safePage > 1,
  };
}

function sendSuccess(req, res, status, message, data, meta = null) {
  return res.status(status).json({
    success: true,
    message: message || 'Request processed successfully',
    data,
    meta,
    error: null,
    requestId: req.requestId || crypto.randomUUID(),
  });
}

function sendError(req, res, status, code, message, details = undefined) {
  const errorObj = {
    code: code || statusToCode(status),
    message: message || 'Request could not be processed',
  };
  if (details !== undefined) {
    errorObj.details = details;
  }
  return res.status(status).json({
    success: false,
    message: errorObj.message,
    data: null,
    meta: null,
    error: errorObj,
    requestId: req.requestId || crypto.randomUUID(),
  });
}

function statusToCode(status) {
  switch (status) {
    case 400:
      return ERROR_CODES.BAD_REQUEST;
    case 401:
      return ERROR_CODES.UNAUTHORIZED;
    case 403:
      return ERROR_CODES.FORBIDDEN;
    case 404:
      return ERROR_CODES.NOT_FOUND;
    case 422:
      return ERROR_CODES.VALIDATION_ERROR;
    case 503:
      return ERROR_CODES.SERVICE_UNAVAILABLE;
    default:
      return ERROR_CODES.INTERNAL_ERROR;
  }
}

module.exports = {
  requestIdMiddleware,
  buildPagination,
  sendSuccess,
  sendError,
};
