const express = require('express');
const {
  getArticles,
  getArticleBySlug,
  createArticle,
  likeArticle,
  addComment,
} = require('./article.controller');

const router = express.Router();

router.get('/', getArticles);
router.post('/', createArticle);
router.get('/:slug', getArticleBySlug);
router.post('/:slug/like', likeArticle);
router.post('/:slug/comments', addComment);

module.exports = router;
