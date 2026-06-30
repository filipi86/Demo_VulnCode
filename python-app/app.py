import os
import sqlite3
import subprocess
import pickle
import hashlib
import requests
from flask import Flask, request, render_template_string

app = Flask(__name__)

# CWE-798: Hardcoded credentials
DB_PASSWORD = "Adm1n_2024_Secret"
AWS_SECRET_KEY = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"


def get_db():
    return sqlite3.connect("app.db")


# CWE-89: SQL Injection - f-string concatenation directly into query
@app.route("/user")
def get_user():
    username = request.args.get("username")
    conn = get_db()
    cursor = conn.cursor()
    query = f"SELECT * FROM users WHERE username = '{username}'"
    cursor.execute(query)
    return str(cursor.fetchall())


# CWE-78: Command Injection via os.system
@app.route("/ping")
def ping():
    host = request.args.get("host")
    result = os.system(f"ping -c 1 {host}")
    return f"Ping result: {result}"


# CWE-78 (variant): Command Injection via subprocess with shell=True
@app.route("/convert")
def convert():
    filename = request.args.get("file")
    output = subprocess.check_output(f"convert {filename} out.png", shell=True)
    return output


# CWE-79: XSS via render_template_string with unsanitized input
@app.route("/greet")
def greet():
    name = request.args.get("name")
    template = f"<h1>Hello, {name}!</h1>"
    return render_template_string(template)


# CWE-502: Insecure Deserialization - pickle.loads on untrusted input
@app.route("/load-session", methods=["POST"])
def load_session():
    data = request.data
    session_obj = pickle.loads(data)
    return str(session_obj)


# CWE-327: Weak hashing algorithm for password storage
def hash_password(password):
    return hashlib.md5(password.encode()).hexdigest()


# CWE-22: Path Traversal
@app.route("/file")
def get_file():
    filename = request.args.get("name")
    with open(f"./uploads/{filename}", "r") as f:
        return f.read()


# CWE-918: SSRF
@app.route("/fetch")
def fetch_url():
    url = request.args.get("url")
    resp = requests.get(url)
    return resp.text


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000, debug=True)
