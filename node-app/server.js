const express = require('express');
const mysql = require('mysql');
const { exec } = require('child_process');
const fs = require('fs');
const xml2js = require('xml2js');
const app = express();

// CWE-798: Hardcoded credentials
const dbConfig = {
  host: 'localhost',
  user: 'admin',
  password: 'P@ssw0rd2024!',
  database: 'shop'
};
const STRIPE_SECRET_KEY = 'sk_live_51H8x2KJ9aBcDeFgHiJkLmNoPqRsTuVwXyZ';

const connection = mysql.createConnection(dbConfig);
app.use(express.json());

// CWE-89: SQL Injection via string concatenation
app.get('/products', (req, res) => {
  const category = req.query.category;
  const query = `SELECT * FROM products WHERE category = '${category}'`;
  connection.query(query, (err, results) => {
    if (err) return res.status(500).send(err.message);
    res.json(results);
  });
});

// CWE-79: Reflected XSS - unsanitized input written into response
app.get('/search', (req, res) => {
  const term = req.query.q;
  res.send(`<html><body><h1>Results for: ${term}</h1></body></html>`);
});

// CWE-78: Command Injection via child_process.exec
app.get('/convert', (req, res) => {
  const filename = req.query.file;
  exec(`convert ${filename} output.png`, (err, stdout, stderr) => {
    if (err) return res.status(500).send(err.message);
    res.send(stdout);
  });
});

// CWE-22: Path Traversal
app.get('/download', (req, res) => {
  const file = req.query.file;
  fs.readFile(`./files/${file}`, (err, data) => {
    if (err) return res.status(500).send(err.message);
    res.send(data);
  });
});

// CWE-502: Insecure Deserialization - eval on user-controlled data
app.post('/import-config', (req, res) => {
  const config = eval(req.body.configString);
  res.json(config);
});

// CWE-611: XXE - XML parser configured to resolve external entities
app.post('/parse-xml', (req, res) => {
  const parser = new xml2js.Parser({ explicitArray: false, resolveEntities: true });
  parser.parseString(req.body.xml, (err, result) => {
    if (err) return res.status(500).send(err.message);
    res.json(result);
  });
});

// CWE-918: SSRF
app.get('/proxy', async (req, res) => {
  const targetUrl = req.query.url;
  const response = await fetch(targetUrl);
  const data = await response.text();
  res.send(data);
});

app.listen(3000, () => console.log('Server running on :3000'));
