const API_URL = "http://localhost:8080/api";

// Reusable AJAX Wrapper
function ajaxRequest(method, endpoint, data = null, successCallback, errorCallback) {
    const token = localStorage.getItem("token");

    $.ajax({
        url: API_URL + endpoint,
        type: method,
        contentType: "application/json",
        headers: {
            "Authorization": token ? "Bearer " + token : ""
        },
        data: data ? JSON.stringify(data) : null,
        success: function(response) {
            if (successCallback) successCallback(response);
        },
        error: function(xhr, status, error) {
            if (xhr.status === 401 && !endpoint.includes("/login")) {
                // Token expired or invalid
                localStorage.removeItem("token");
                window.location.href = "index.html";
                return;
            }
            
            let errorMessage = "An error occurred";
            if (xhr.responseJSON && xhr.responseJSON.error) {
                errorMessage = xhr.responseJSON.error;
            }
            
            if (errorCallback) {
                errorCallback(errorMessage);
            } else {
                showToast(errorMessage, "danger");
            }
        }
    });
}

// Toast Notification
function showToast(message, type = "success") {
    // Create toast container if not exists
    if ($("#toast-container").length === 0) {
        $("body").append('<div id="toast-container" class="position-fixed top-0 end-0 p-3" style="z-index: 1100"></div>');
    }

    const toastId = "toast-" + Date.now();
    const toastHtml = `
        <div id="${toastId}" class="toast align-items-center text-white bg-${type} border-0" role="alert" aria-live="assertive" aria-atomic="true">
            <div class="d-flex">
                <div class="toast-body">
                    ${message}
                </div>
                <button type="button" class="btn-close btn-close-white me-2 m-auto" data-bs-dismiss="toast" aria-label="Close"></button>
            </div>
        </div>
    `;

    $("#toast-container").append(toastHtml);
    const toastElement = document.getElementById(toastId);
    const toast = new bootstrap.Toast(toastElement);
    toast.show();

    // Remove after hide
    toastElement.addEventListener('hidden.bs.toast', function () {
        $(this).remove();
    });
}

// Auth Check (Run on every protected page)
function checkAuth() {
    if (!localStorage.getItem("token")) {
        window.location.href = "index.html";
    }
}
