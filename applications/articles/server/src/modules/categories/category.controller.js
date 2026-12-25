const Category = require('./category.model');
const { categoriesData } = require('../../data/seedData');
const { getDbStatus } = require('../../config/db');
const { ERROR_CODES } = require('../../constants');
const { buildPagination, sendSuccess, sendError } = require('../../common/contract');

exports.getCategories = async (req, res) => {
  try {
    if (getDbStatus()) {
      const categories = await Category.find().sort({ name: 1 });
      return sendSuccess(req, res, 200, 'Categories retrieved successfully', categories, {
        pagination: buildPagination(1, Math.max(categories.length, 20), categories.length),
        count: categories.length,
      });
    }
    return sendSuccess(req, res, 200, 'Categories retrieved successfully', categoriesData, {
      pagination: buildPagination(1, Math.max(categoriesData.length, 20), categoriesData.length),
      count: categoriesData.length,
    });
  } catch (error) {
    return sendError(req, res, 500, ERROR_CODES.INTERNAL_ERROR, error.message);
  }
};

exports.createCategory = async (req, res) => {
  try {
    const { name, description, icon } = req.body;
    if (!name || !String(name).trim()) {
      return sendError(req, res, 400, ERROR_CODES.VALIDATION_ERROR, 'Category name is required');
    }
    const cleanName = String(name).trim();
    const slug = cleanName.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)+/g, '');

    if (getDbStatus()) {
      const newCategory = await Category.create({ name: cleanName, slug, description, icon });
      return sendSuccess(req, res, 201, 'Category created successfully', newCategory);
    }

    const mockCategory = { id: Date.now().toString(), name: cleanName, slug, description, icon };
    return sendSuccess(req, res, 201, 'Category created successfully', mockCategory);
  } catch (error) {
    return sendError(req, res, 400, ERROR_CODES.BAD_REQUEST, error.message);
  }
};
