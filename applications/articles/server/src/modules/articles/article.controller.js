const Article = require('./article.model');
const { articlesData } = require('../../data/seedData');
const { getDbStatus } = require('../../config/db');
const { ERROR_CODES } = require('../../constants');
const { buildPagination, sendSuccess, sendError } = require('../../common/contract');

let memoryArticles = [...articlesData];

function toSlug(text) {
  return String(text || '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/(^-|-$)+/g, '');
}

exports.getArticles = async (req, res) => {
  try {
    const { category, fruitType, search, tag } = req.query;

    if (getDbStatus()) {
      const query = {};
      if (category && category !== 'All') {
        query.category = new RegExp(category, 'i');
      }
      if (fruitType && fruitType !== 'All') {
        query.fruitType = fruitType;
      }
      if (tag) {
        query.tags = { $in: [tag] };
      }
      if (search) {
        query.$or = [
          { title: { $regex: search, $options: 'i' } },
          { excerpt: { $regex: search, $options: 'i' } },
          { content: { $regex: search, $options: 'i' } },
        ];
      }

      const articles = await Article.find(query).sort({ createdAt: -1 });
      return sendSuccess(req, res, 200, 'Articles retrieved successfully', articles, {
        pagination: buildPagination(1, Math.max(articles.length, 20), articles.length),
        count: articles.length,
      });
    }

    // In-memory fallback when MongoDB is unavailable
    let filtered = [...memoryArticles];
    if (category && category !== 'All') {
      filtered = filtered.filter((a) => a.category.toLowerCase().includes(category.toLowerCase()));
    }
    if (fruitType && fruitType !== 'All') {
      filtered = filtered.filter((a) => a.fruitType.toLowerCase() === fruitType.toLowerCase());
    }
    if (tag) {
      filtered = filtered.filter((a) => a.tags && a.tags.includes(tag));
    }
    if (search) {
      const s = search.toLowerCase();
      filtered = filtered.filter(
        (a) => a.title.toLowerCase().includes(s) || a.excerpt.toLowerCase().includes(s) || a.content.toLowerCase().includes(s)
      );
    }

    return sendSuccess(req, res, 200, 'Articles retrieved successfully', filtered, {
      pagination: buildPagination(1, Math.max(filtered.length, 20), filtered.length),
      count: filtered.length,
    });
  } catch (error) {
    return sendError(req, res, 500, ERROR_CODES.INTERNAL_ERROR, error.message);
  }
};

exports.getArticleBySlug = async (req, res) => {
  try {
    const { slug } = req.params;

    if (getDbStatus()) {
      const article = await Article.findOneAndUpdate(
        { slug },
        { $inc: { views: 1 } },
        { new: true }
      );
      if (!article) {
        return sendError(req, res, 404, ERROR_CODES.NOT_FOUND, 'Article not found');
      }
      return sendSuccess(req, res, 200, 'Article retrieved successfully', article);
    }

    const article = memoryArticles.find((a) => a.slug === slug || a.id === slug);
    if (!article) {
      return sendError(req, res, 404, ERROR_CODES.NOT_FOUND, 'Article not found');
    }
    article.views = (article.views || 0) + 1;
    return sendSuccess(req, res, 200, 'Article retrieved successfully', article);
  } catch (error) {
    return sendError(req, res, 500, ERROR_CODES.INTERNAL_ERROR, error.message);
  }
};

exports.createArticle = async (req, res) => {
  try {
    const { title, excerpt, content, coverImage, category, fruitType, tags, readTimeMinutes, author } = req.body;
    if (!title || !String(title).trim() || !content || !String(content).trim()) {
      return sendError(req, res, 400, ERROR_CODES.VALIDATION_ERROR, 'Title and content are required');
    }

    if (process.env.NODE_ENV === 'production' && !getDbStatus()) {
      return sendError(req, res, 503, ERROR_CODES.SERVICE_UNAVAILABLE, 'Database service unavailable in production mode');
    }

    const slug = toSlug(title);
    const derivedExcerpt = excerpt && String(excerpt).trim()
      ? String(excerpt).trim()
      : String(content).replace(/\s+/g, ' ').trim().slice(0, 160);

    const newArticleData = {
      title: String(title).trim(),
      slug,
      excerpt: derivedExcerpt,
      content: String(content),
      coverImage: coverImage || 'https://images.unsplash.com/photo-1464965911861-746a04b4bca6?auto=format&fit=crop&w=1200&q=80',
      category: category || 'Cultivation & Farming',
      fruitType: fruitType || 'Strawberry',
      tags: Array.isArray(tags) ? tags : ['Fruit', 'Fresh'],
      readTimeMinutes: Number(readTimeMinutes) || 5,
      author: author || {
        name: 'Berry Fresh Specialist',
        role: 'Agricultural Contributor',
        avatar: 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=200&q=80',
      },
      likes: 0,
      views: 1,
      createdAt: new Date(),
      comments: [],
    };

    if (getDbStatus()) {
      const saved = await Article.create(newArticleData);
      return sendSuccess(req, res, 201, 'Article created successfully', saved);
    }

    newArticleData.id = Date.now().toString();
    memoryArticles.unshift(newArticleData);
    return sendSuccess(req, res, 201, 'Article created successfully', newArticleData);
  } catch (error) {
    return sendError(req, res, 400, ERROR_CODES.BAD_REQUEST, error.message);
  }
};

exports.likeArticle = async (req, res) => {
  try {
    const { slug } = req.params;

    if (getDbStatus()) {
      const updated = await Article.findOneAndUpdate(
        { slug },
        { $inc: { likes: 1 } },
        { new: true }
      );
      if (!updated) {
        return sendError(req, res, 404, ERROR_CODES.NOT_FOUND, 'Article not found');
      }
      return sendSuccess(req, res, 200, 'Article liked successfully', { likes: updated.likes });
    }

    const article = memoryArticles.find((a) => a.slug === slug || a.id === slug);
    if (!article) return sendError(req, res, 404, ERROR_CODES.NOT_FOUND, 'Article not found');
    article.likes = (article.likes || 0) + 1;
    return sendSuccess(req, res, 200, 'Article liked successfully', { likes: article.likes });
  } catch (error) {
    return sendError(req, res, 500, ERROR_CODES.INTERNAL_ERROR, error.message);
  }
};

exports.addComment = async (req, res) => {
  try {
    const { slug } = req.params;
    const { authorName, content } = req.body;
    if (!authorName || !String(authorName).trim() || !content || !String(content).trim()) {
      return sendError(req, res, 400, ERROR_CODES.VALIDATION_ERROR, 'Author name and comment content are required');
    }

    const newComment = {
      authorName: String(authorName).trim(),
      content: String(content).trim(),
      createdAt: new Date(),
    };

    if (getDbStatus()) {
      const updated = await Article.findOneAndUpdate(
        { slug },
        { $push: { comments: newComment } },
        { new: true }
      );
      if (!updated) {
        return sendError(req, res, 404, ERROR_CODES.NOT_FOUND, 'Article not found');
      }
      return sendSuccess(req, res, 201, 'Comment added successfully', updated.comments);
    }

    const article = memoryArticles.find((a) => a.slug === slug || a.id === slug);
    if (!article) return sendError(req, res, 404, ERROR_CODES.NOT_FOUND, 'Article not found');
    article.comments = article.comments || [];
    newComment._id = Date.now().toString();
    article.comments.push(newComment);
    return sendSuccess(req, res, 201, 'Comment added successfully', article.comments);
  } catch (error) {
    return sendError(req, res, 500, ERROR_CODES.INTERNAL_ERROR, error.message);
  }
};
