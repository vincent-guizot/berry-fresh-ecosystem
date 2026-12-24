const { APP_VERSION } = require('../constants');

const envelope = (dataSchema, metaSchema = { type: 'object', nullable: true }) => ({
  type: 'object',
  required: ['success', 'message', 'data', 'meta', 'error', 'requestId'],
  properties: {
    success: { type: 'boolean', example: true },
    message: { type: 'string' },
    data: dataSchema,
    meta: metaSchema,
    error: { $ref: '#/components/schemas/ErrorBody', nullable: true },
    requestId: { type: 'string', format: 'uuid' },
  },
});

const ok = (description, dataSchema, metaSchema) => ({
  description,
  content: { 'application/json': { schema: envelope(dataSchema, metaSchema) } },
});

const err = (description) => ({
  description,
  content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorEnvelope' } } },
});

const openapiSpec = {
  openapi: '3.0.3',
  info: {
    title: 'Berry Fresh Knowledge & Articles API',
    version: APP_VERSION,
    description:
      'REST API for Berry Fresh educational articles, categories, comments, likes, and observability. All responses follow the canonical 6-key envelope with X-Request-Id.',
  },
  servers: [{ url: 'http://localhost:5000', description: 'Local Articles API' }],
  components: {
    schemas: {
      ErrorBody: {
        type: 'object',
        nullable: true,
        required: ['code', 'message'],
        properties: {
          code: { type: 'string' },
          message: { type: 'string' },
          details: { type: 'object', nullable: true, additionalProperties: true },
        },
      },
      ErrorEnvelope: {
        type: 'object',
        required: ['success', 'message', 'data', 'meta', 'error', 'requestId'],
        properties: {
          success: { type: 'boolean', example: false },
          message: { type: 'string' },
          data: { type: 'object', nullable: true, example: null },
          meta: { type: 'object', nullable: true, example: null },
          error: { $ref: '#/components/schemas/ErrorBody' },
          requestId: { type: 'string', format: 'uuid' },
        },
      },
      Article: {
        type: 'object',
        properties: {
          id: { type: 'string' },
          title: { type: 'string' },
          slug: { type: 'string' },
          excerpt: { type: 'string' },
          content: { type: 'string' },
          coverImage: { type: 'string' },
          category: { type: 'string' },
          fruitType: { type: 'string' },
          tags: { type: 'array', items: { type: 'string' } },
          readTimeMinutes: { type: 'integer' },
          likes: { type: 'integer' },
          views: { type: 'integer' },
          comments: {
            type: 'array',
            items: { $ref: '#/components/schemas/Comment' },
          },
          createdAt: { type: 'string', format: 'date-time' },
        },
      },
      CreateArticleRequest: {
        type: 'object',
        required: ['title', 'content'],
        properties: {
          title: { type: 'string' },
          excerpt: { type: 'string' },
          content: { type: 'string' },
          coverImage: { type: 'string' },
          category: { type: 'string' },
          fruitType: { type: 'string' },
          tags: { type: 'array', items: { type: 'string' } },
          readTimeMinutes: { type: 'integer' },
        },
      },
      Comment: {
        type: 'object',
        properties: {
          authorName: { type: 'string' },
          content: { type: 'string' },
          createdAt: { type: 'string', format: 'date-time' },
        },
      },
      CreateCommentRequest: {
        type: 'object',
        required: ['authorName', 'content'],
        properties: {
          authorName: { type: 'string' },
          content: { type: 'string' },
        },
      },
      Category: {
        type: 'object',
        properties: {
          id: { type: 'string' },
          name: { type: 'string' },
          slug: { type: 'string' },
          description: { type: 'string' },
          icon: { type: 'string' },
        },
      },
      CreateCategoryRequest: {
        type: 'object',
        required: ['name'],
        properties: {
          name: { type: 'string' },
          description: { type: 'string' },
          icon: { type: 'string' },
        },
      },
    },
  },
  paths: {
    '/health': { get: { tags: ['Observability'], summary: 'Health check', responses: { 200: ok('Healthy', { type: 'object' }) } } },
    '/version': { get: { tags: ['Observability'], summary: 'Service version', responses: { 200: ok('Version', { type: 'object' }) } } },
    '/public': { get: { tags: ['Observability'], summary: 'Public metadata', responses: { 200: ok('Metadata', { type: 'object' }) } } },
    '/monitoring': { get: { tags: ['Observability'], summary: 'Runtime metrics', responses: { 200: ok('Metrics', { type: 'object' }) } } },
    '/activities': { get: { tags: ['Observability'], summary: 'Recent request logs', responses: { 200: ok('Activities', { type: 'array', items: { type: 'object' } }) } } },
    '/api/articles': {
      get: {
        tags: ['Articles'],
        summary: 'List articles with filtering',
        parameters: [
          { name: 'category', in: 'query', schema: { type: 'string' } },
          { name: 'fruitType', in: 'query', schema: { type: 'string' } },
          { name: 'search', in: 'query', schema: { type: 'string' } },
          { name: 'tag', in: 'query', schema: { type: 'string' } },
        ],
        responses: { 200: ok('Articles retrieved', { type: 'array', items: { $ref: '#/components/schemas/Article' } }) },
      },
      post: {
        tags: ['Articles'],
        summary: 'Create a new article',
        requestBody: { required: true, content: { 'application/json': { schema: { $ref: '#/components/schemas/CreateArticleRequest' } } } },
        responses: {
          201: ok('Article created', { $ref: '#/components/schemas/Article' }),
          400: err('Validation error'),
        },
      },
    },
    '/api/articles/{slug}': {
      get: {
        tags: ['Articles'],
        summary: 'Get article detail by slug',
        parameters: [{ name: 'slug', in: 'path', required: true, schema: { type: 'string' } }],
        responses: {
          200: ok('Article retrieved', { $ref: '#/components/schemas/Article' }),
          404: err('Article not found'),
        },
      },
    },
    '/api/articles/{slug}/like': {
      post: {
        tags: ['Articles'],
        summary: 'Increment article like counter',
        parameters: [{ name: 'slug', in: 'path', required: true, schema: { type: 'string' } }],
        responses: {
          200: ok('Like recorded', { type: 'object', properties: { likes: { type: 'integer' } } }),
          404: err('Article not found'),
        },
      },
    },
    '/api/articles/{slug}/comments': {
      post: {
        tags: ['Articles'],
        summary: 'Append comment to article',
        parameters: [{ name: 'slug', in: 'path', required: true, schema: { type: 'string' } }],
        requestBody: { required: true, content: { 'application/json': { schema: { $ref: '#/components/schemas/CreateCommentRequest' } } } },
        responses: {
          201: ok('Comment added', { type: 'array', items: { $ref: '#/components/schemas/Comment' } }),
          400: err('Validation error'),
          404: err('Article not found'),
        },
      },
    },
    '/api/categories': {
      get: {
        tags: ['Categories'],
        summary: 'List article categories',
        responses: { 200: ok('Categories retrieved', { type: 'array', items: { $ref: '#/components/schemas/Category' } }) },
      },
      post: {
        tags: ['Categories'],
        summary: 'Create article category',
        requestBody: { required: true, content: { 'application/json': { schema: { $ref: '#/components/schemas/CreateCategoryRequest' } } } },
        responses: {
          201: ok('Category created', { $ref: '#/components/schemas/Category' }),
          400: err('Validation error'),
        },
      },
    },
  },
};

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>Berry Fresh Articles API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  <style>body { margin: 0; background: #fafafa; }</style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({ url: '/api/docs.json', dom_id: '#swagger-ui', deepLinking: true });
    };
  </script>
</body>
</html>`;

function registerDocsRoutes(app) {
  app.get('/api/docs.json', (req, res) => res.json(openapiSpec));
  app.get('/api/docs', (req, res) => res.type('html').send(swaggerHTML));
}

module.exports = { openapiSpec, registerDocsRoutes };
