<?php
echo file_get_contents($_COOKIE['u']);
curl_init($_COOKIE['u']);
echo file_get_contents($_GET['u']);
echo file_get_contents('https://example.com');
