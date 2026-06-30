package com.drogonsec.vulndemo;

import java.io.*;
import java.sql.*;
import java.security.MessageDigest;
import org.springframework.web.bind.annotation.*;

@RestController
public class VulnController {

    // CWE-798: Hardcoded credentials
    private static final String DB_PASSWORD = "RootPass123!";
    private static final String JWT_SECRET = "my-super-secret-jwt-key-do-not-share";

    // CWE-89: SQL Injection - Statement built via string concatenation
    @GetMapping("/user")
    public String getUser(@RequestParam String username) throws SQLException {
        Connection conn = DriverManager.getConnection(
            "jdbc:mysql://localhost:3306/shop", "root", DB_PASSWORD);
        Statement stmt = conn.createStatement();
        String query = "SELECT * FROM users WHERE username = '" + username + "'";
        ResultSet rs = stmt.executeQuery(query);
        StringBuilder sb = new StringBuilder();
        while (rs.next()) {
            sb.append(rs.getString("email"));
        }
        return sb.toString();
    }

    // CWE-78: Command Injection via Runtime.exec
    @GetMapping("/ping")
    public String ping(@RequestParam String host) throws IOException {
        Process p = Runtime.getRuntime().exec("ping -c 1 " + host);
        BufferedReader reader = new BufferedReader(new InputStreamReader(p.getInputStream()));
        StringBuilder output = new StringBuilder();
        String line;
        while ((line = reader.readLine()) != null) {
            output.append(line);
        }
        return output.toString();
    }

    // CWE-22: Path Traversal
    @GetMapping("/file")
    public byte[] getFile(@RequestParam String name) throws IOException {
        File file = new File("./uploads/" + name);
        return java.nio.file.Files.readAllBytes(file.toPath());
    }

    // CWE-502: Insecure Deserialization - ObjectInputStream on user-controlled data
    @PostMapping("/load")
    public String loadObject(@RequestBody byte[] data) throws Exception {
        ObjectInputStream ois = new ObjectInputStream(new ByteArrayInputStream(data));
        Object obj = ois.readObject();
        return obj.toString();
    }

    // CWE-327: Weak cryptographic hash (MD5)
    public String hashPassword(String password) throws Exception {
        MessageDigest md = MessageDigest.getInstance("MD5");
        byte[] digest = md.digest(password.getBytes());
        return digest.toString();
    }

    // CWE-79: XSS - request param reflected directly into HTML response
    @GetMapping("/greet")
    public String greet(@RequestParam String name) {
        return "<html><body><h1>Welcome, " + name + "!</h1></body></html>";
    }
}
