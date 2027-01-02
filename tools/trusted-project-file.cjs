'use strict';
// These tools execute generated code; a path check is not a sandbox. Only use
// bundles produced by a trusted build. Resolve symlinks before enforcing the
// repository boundary, so an in-tree symlink cannot escape it accidentally.
const fs = require('node:fs');
const path = require('node:path');
const root = fs.realpathSync(path.resolve(__dirname, '..'));

module.exports = function projectFile(input, extension, label) {
  const file = fs.realpathSync(path.resolve(root, input));
  const relative = path.relative(root, file);
  if (relative === '..' || relative.startsWith('..' + path.sep) || path.isAbsolute(relative)) {
    throw new Error(`${label} must be within the repository`);
  }
  if (extension && path.extname(file) !== extension) {
    throw new Error(`${label} must be a ${extension} file`);
  }
  if (!fs.statSync(file).isFile()) throw new Error(`${label} must be a regular file`);
  return file;
};
