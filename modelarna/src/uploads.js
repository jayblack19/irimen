const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const multer = require('multer');
const config = require('./config');

const dirs = {
  files: path.join(config.uploadDir, 'files'), // private – downloaded only through /download
  images: path.join(config.uploadDir, 'images'), // public
  previews: path.join(config.uploadDir, 'previews'), // public 3D previews
};
for (const d of Object.values(dirs)) fs.mkdirSync(d, { recursive: true });

const MODEL_EXT = ['.stl', '.3mf', '.obj', '.step', '.stp', '.zip', '.amf', '.ply', '.blend', '.f3d', '.scad'];
const IMAGE_EXT = ['.jpg', '.jpeg', '.png', '.webp', '.gif'];
const PREVIEW_EXT = ['.stl'];

const allowed = { file: MODEL_EXT, images: IMAGE_EXT, preview: PREVIEW_EXT };
const target = { file: dirs.files, images: dirs.images, preview: dirs.previews };

const storage = multer.diskStorage({
  destination: (req, file, cb) => cb(null, target[file.fieldname]),
  filename: (req, file, cb) => {
    const ext = path.extname(file.originalname).toLowerCase();
    cb(null, `${Date.now()}-${crypto.randomBytes(8).toString('hex')}${ext}`);
  },
});

const modelUpload = multer({
  storage,
  limits: { fileSize: config.maxModelFileMb * 1024 * 1024, files: 10 },
  fileFilter: (req, file, cb) => {
    const ext = path.extname(file.originalname).toLowerCase();
    if (!allowed[file.fieldname]?.includes(ext)) {
      const err = new Error('bad-type');
      err.code = 'BAD_TYPE';
      err.fileName = file.originalname;
      return cb(err);
    }
    // Images have a smaller limit; checked after upload in the route.
    cb(null, true);
  },
}).fields([
  { name: 'file', maxCount: 1 },
  { name: 'images', maxCount: 8 },
  { name: 'preview', maxCount: 1 },
]);

/** Run multer and turn its errors into a message instead of a crash. */
function handleModelUpload(req, res) {
  return new Promise((resolve) => {
    modelUpload(req, res, (err) => {
      if (!err) return resolve(null);
      if (err.code === 'BAD_TYPE') return resolve(req.t('form.errType', { name: err.fileName }));
      if (err.code === 'LIMIT_FILE_SIZE') return resolve(req.t('form.errSize'));
      if (err.code === 'LIMIT_UNEXPECTED_FILE' || err.code === 'LIMIT_FILE_COUNT') return resolve(req.t('auth.invalid'));
      resolve(err.message);
    });
  });
}

function removeFile(absPath) {
  if (absPath) fs.rm(absPath, { force: true }, () => {});
}

function publicUrl(absPath) {
  return '/uploads/' + path.relative(config.uploadDir, absPath).split(path.sep).join('/');
}

module.exports = { dirs, handleModelUpload, removeFile, publicUrl };
