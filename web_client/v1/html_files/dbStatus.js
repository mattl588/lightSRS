async function checkStatus() {
    const res = await fetch("/upload_status");
    const data = await res.json();

    if (data.db_exists) {
        document.getElementById("dbStatus").textContent = "Collection Available";
    } else {
        document.getElementById("dbStatus").textContent = "Collection Unavailable";
    }
}

// Call on page load:
checkStatus();