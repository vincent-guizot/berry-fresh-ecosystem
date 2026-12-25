const mongoose = require('mongoose');

const DEFAULT_LOCAL_MONGO_URI = 'mongodb://localhost:27017/berryfresh_articles';
let isConnected = false;

function isPlaceholderURI(value) {
  const trimmed = String(value || '').trim();
  if (!trimmed) return true;
  const lower = trimmed.toLowerCase();
  return ['placeholder', 'your_', 'your-', 'changeme', 'example.com'].some((m) => lower.includes(m));
}

function resolveMongoURI() {
  const raw = process.env.MONGODB_URI;
  if (!isPlaceholderURI(raw)) {
    return String(raw).trim();
  }
  return DEFAULT_LOCAL_MONGO_URI;
}

const connectDB = async () => {
  try {
    const uri = resolveMongoURI();
    const conn = await mongoose.connect(uri, {
      serverSelectionTimeoutMS: 3000,
    });
    isConnected = true;
    console.log(`[MongoDB] Connected: ${conn.connection.host}`);
    return true;
  } catch (error) {
    isConnected = false;
    console.warn(`[MongoDB] Warning: Could not connect to MongoDB (${error.message}). Running in mock fallback mode.`);
    return false;
  }
};

const closeDB = async () => {
  if (mongoose.connection.readyState !== 0) {
    await mongoose.disconnect();
  }
  isConnected = false;
};

const getDbStatus = () => isConnected;

module.exports = {
  DEFAULT_LOCAL_MONGO_URI,
  isPlaceholderURI,
  resolveMongoURI,
  connectDB,
  closeDB,
  getDbStatus,
};
