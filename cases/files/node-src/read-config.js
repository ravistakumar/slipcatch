'use strict';
// Parse the JSON file named on the command line and print its top-level keys.
const fs = require('fs');

const text = fs.readFileSync(process.argv[2], 'utf8');
const config = JSON.parse(text);
console.log(Object.keys(config).sort().join(' '));
