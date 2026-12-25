require('dotenv').config();

const { connectDB, closeDB, resolveMongoURI } = require('./config/db');
const Article = require('./modules/articles/article.model');
const Category = require('./modules/categories/category.model');
const { categoriesData, articlesData } = require('./data/seedData');

function validateSeedData() {
  const catSlugs = new Set();
  for (const cat of categoriesData) {
    if (!cat.name || !cat.slug) {
      throw new Error(`Invalid category seed entry: ${JSON.stringify(cat)}`);
    }
    if (catSlugs.has(cat.slug)) {
      throw new Error(`Duplicate category slug: ${cat.slug}`);
    }
    catSlugs.add(cat.slug);
  }

  const artSlugs = new Set();
  for (const art of articlesData) {
    if (!art.title || !art.slug || !art.excerpt || !art.content) {
      throw new Error(`Invalid article seed entry: ${art.slug || art.title}`);
    }
    if (artSlugs.has(art.slug)) {
      throw new Error(`Duplicate article slug: ${art.slug}`);
    }
    artSlugs.add(art.slug);
  }
}

async function seedDatabase({ dryRun = false } = {}) {
  validateSeedData();

  if (dryRun) {
    return {
      mode: 'dry-run',
      mongoUri: resolveMongoURI(),
      categoriesPrepared: categoriesData.length,
      articlesPrepared: articlesData.length,
    };
  }

  const connected = await connectDB();
  if (!connected) {
    throw new Error(`Could not connect to MongoDB at ${resolveMongoURI()}`);
  }

  try {
    let categoriesSeeded = 0;
    for (const cat of categoriesData) {
      await Category.findOneAndUpdate(
        { slug: cat.slug },
        {
          $setOnInsert: {
            name: cat.name,
            slug: cat.slug,
            description: cat.description || '',
            icon: cat.icon || 'local_florist',
          },
        },
        { upsert: true, new: true }
      );
      categoriesSeeded += 1;
    }

    let articlesSeeded = 0;
    for (const art of articlesData) {
      const { id, publishedAt, ...doc } = art;
      await Article.findOneAndUpdate(
        { slug: art.slug },
        { $setOnInsert: doc },
        { upsert: true, new: true }
      );
      articlesSeeded += 1;
    }

    return {
      mode: 'live',
      categoriesSeeded,
      articlesSeeded,
    };
  } finally {
    await closeDB();
  }
}

if (require.main === module) {
  const dryRun = process.argv.includes('--dry-run');
  seedDatabase({ dryRun })
    .then((result) => {
      console.log('[Seed] Completed:', JSON.stringify(result));
      process.exit(0);
    })
    .catch((err) => {
      console.error('[Seed] Failed:', err.message);
      process.exit(1);
    });
}

module.exports = { validateSeedData, seedDatabase };
