<?php
// CWE-798: Hardcoded credentials
$db_host = "localhost";
$db_user = "root";
$db_pass = "MyP@ssw0rd!";
$api_key = "AIzaSyD-9tSrke72PouQMnMX-a7eZSW0jVF5e1";

$conn = mysqli_connect($db_host, $db_user, $db_pass, "shop");

// CWE-89: SQL Injection - direct concatenation of GET param into query
if (isset($_GET['username'])) {
    $username = $_GET['username'];
    $query = "SELECT * FROM users WHERE username = '" . $username . "'";
    $result = mysqli_query($conn, $query);
    while ($row = mysqli_fetch_assoc($result)) {
        echo $row['email'];
    }
}

// CWE-78: Command Injection via shell_exec
if (isset($_GET['host'])) {
    $host = $_GET['host'];
    $output = shell_exec("ping -c 1 " . $host);
    echo $output;
}

// CWE-79: Reflected XSS - echoing raw GET param into HTML
if (isset($_GET['name'])) {
    echo "<h1>Welcome, " . $_GET['name'] . "!</h1>";
}

// CWE-22: Path Traversal - file param used directly in include/read
if (isset($_GET['page'])) {
    include($_GET['page'] . '.php');
}

// CWE-502: Insecure Deserialization - unserialize on user-controlled input
if (isset($_POST['data'])) {
    $obj = unserialize($_POST['data']);
    var_dump($obj);
}

// CWE-327: Weak hashing for passwords
function hash_password($password) {
    return md5($password);
}

// CWE-918: SSRF - fetching arbitrary user-supplied URL
if (isset($_GET['url'])) {
    $content = file_get_contents($_GET['url']);
    echo $content;
}
?>
