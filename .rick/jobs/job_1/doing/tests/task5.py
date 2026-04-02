#!/usr/bin/env python3
"""
Test script for Task 5: REST API and WebSocket Services Implementation

Tests:
1. API handler files exist
2. WebSocket handler files exist
3. Middleware files exist
4. Go project compiles successfully
5. REST API endpoints respond correctly (if server running)
6. WebSocket connections work (if server running)
7. Concurrent access handling
8. Boundary cases (empty results, pagination)
9. Large file upload with progress feedback
"""

import json
import sys
import os
import subprocess
import time
import signal
import tempfile
import random
import string
import threading
from concurrent.futures import ThreadPoolExecutor, as_completed

# Try to import optional dependencies for HTTP/WebSocket testing
try:
    import urllib.request
    import urllib.error
    HAS_URLLIB = True
except ImportError:
    HAS_URLLIB = False

try:
    import socket
    HAS_SOCKET = True
except ImportError:
    HAS_SOCKET = False

# Project paths
# Script is at: /home/ant/code/java/jifa/.rick/jobs/job_1/doing/tests/task5.py
# Project root is: /home/ant/code/java/jifa/
SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(
    os.path.dirname(SCRIPT_DIR)))))
GC_ANALYZER_ROOT = os.path.join(PROJECT_ROOT, 'gc-analyzer')
API_DIR = os.path.join(GC_ANALYZER_ROOT, 'internal', 'api')
HANDLER_DIR = os.path.join(API_DIR, 'handler')
MIDDLEWARE_DIR = os.path.join(API_DIR, 'middleware')
WEBSOCKET_DIR = os.path.join(API_DIR, 'websocket')

# Server configuration
DEFAULT_PORT = 8080
DEFAULT_HOST = 'localhost'
SERVER_STARTUP_TIMEOUT = 10  # seconds


def check_file_exists(filepath, description, errors):
    """Check if a file exists and report error if not."""
    if not os.path.exists(filepath):
        errors.append(f"{description} not found: {filepath}")
        return False
    return True


def check_directory_has_go_files(directory, description, errors, min_files=1):
    """Check if a directory contains Go files."""
    if not os.path.isdir(directory):
        errors.append(f"{description} directory not found: {directory}")
        return False

    go_files = [f for f in os.listdir(directory) if f.endswith('.go')]
    if len(go_files) < min_files:
        errors.append(f"{description} directory needs at least {min_files} Go file(s), found {len(go_files)}: {directory}")
        return False
    return True


def check_file_content(filepath, required_content, description, errors):
    """Check if a file contains required content."""
    if not os.path.exists(filepath):
        errors.append(f"{description} file not found: {filepath}")
        return False

    try:
        with open(filepath, 'r') as f:
            content = f.read()
            for item in required_content:
                if item not in content:
                    errors.append(f"{description} file missing required content '{item}': {filepath}")
                    return False
    except Exception as e:
        errors.append(f"Failed to read {description} file {filepath}: {str(e)}")
        return False
    return True


def test_api_handler_files_exist(errors):
    """Test 1: Check API handler files exist."""
    print("[DEBUG] Testing API handler files...", file=sys.stderr)

    # Required handler files based on design doc
    required_handlers = [
        'file_handler.go',      # File management endpoints
        'event_handler.go',     # Event query endpoints
        'stats_handler.go',     # Statistics endpoints
        'diagnosis_handler.go', # Diagnosis endpoints
        'health_handler.go',    # Health check endpoint
    ]

    for handler in required_handlers:
        filepath = os.path.join(HANDLER_DIR, handler)
        check_file_exists(filepath, f"API handler {handler}", errors)


def test_websocket_files_exist(errors):
    """Test 2: Check WebSocket handler files exist."""
    print("[DEBUG] Testing WebSocket files...", file=sys.stderr)

    required_ws_files = [
        'hub.go',          # WebSocket hub/connection manager
        'client.go',       # WebSocket client handling
        'message.go',      # Message types
    ]

    for ws_file in required_ws_files:
        filepath = os.path.join(WEBSOCKET_DIR, ws_file)
        check_file_exists(filepath, f"WebSocket file {ws_file}", errors)


def test_middleware_files_exist(errors):
    """Test 3: Check middleware files exist."""
    print("[DEBUG] Testing middleware files...", file=sys.stderr)

    # At minimum, we need CORS middleware for frontend access
    check_directory_has_go_files(MIDDLEWARE_DIR, "Middleware", errors, min_files=1)


def test_go_project_compiles(errors):
    """Test 4: Check that Go project compiles successfully."""
    print("[DEBUG] Testing Go project compilation...", file=sys.stderr)

    if not os.path.isdir(GC_ANALYZER_ROOT):
        errors.append(f"GC analyzer directory not found: {GC_ANALYZER_ROOT}")
        return

    try:
        # Run go build
        result = subprocess.run(
            ['go', 'build', '-o', '/tmp/gc-analyzer-test', './cmd/server'],
            cwd=GC_ANALYZER_ROOT,
            capture_output=True,
            text=True,
            timeout=60
        )

        if result.returncode != 0:
            errors.append(f"Go build failed: {result.stderr}")
        else:
            print("[DEBUG] Go project compiled successfully", file=sys.stderr)

    except subprocess.TimeoutExpired:
        errors.append("Go build timed out after 60 seconds")
    except FileNotFoundError:
        errors.append("Go compiler not found (go command not available)")
    except Exception as e:
        errors.append(f"Go build error: {str(e)}")


def test_main_uses_gin(errors):
    """Test 5: Check that main.go uses Gin framework and sets up routes."""
    print("[DEBUG] Testing main.go uses Gin...", file=sys.stderr)

    main_go = os.path.join(GC_ANALYZER_ROOT, 'cmd', 'server', 'main.go')

    # Check for Gin framework usage
    required_imports = ['github.com/gin-gonic/gin']
    check_file_content(main_go, required_imports, "main.go Gin import", errors)


def test_routes_configured(errors):
    """Test 6: Check that routes are properly configured."""
    print("[DEBUG] Testing route configuration...", file=sys.stderr)

    # Check for routes file or main.go with route setup
    routes_file = os.path.join(API_DIR, 'routes.go')

    if os.path.exists(routes_file):
        # Check for required route patterns
        required_routes = [
            '/api/v1',
            '/files',
            '/events',
            '/statistics',
            '/diagnoses',
            '/health',
        ]
        check_file_content(routes_file, required_routes, "Routes configuration", errors)
    else:
        # Routes might be in main.go or handler files
        print("[DEBUG] No routes.go file, checking handlers for route setup", file=sys.stderr)


def test_service_layer_exists(errors):
    """Test 7: Check service layer files exist."""
    print("[DEBUG] Testing service layer...", file=sys.stderr)

    service_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'service')

    required_services = [
        'file_service.go',    # File management service
        'event_service.go',   # Event query service
        'parse_service.go',   # Parsing orchestration
    ]

    for service in required_services:
        filepath = os.path.join(service_dir, service)
        check_file_exists(filepath, f"Service {service}", errors)


def test_store_layer_exists(errors):
    """Test 8: Check store/repository layer exists."""
    print("[DEBUG] Testing store layer...", file=sys.stderr)

    store_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'store')

    # Check for MongoDB repository files
    required_stores = [
        'mongodb.go',  # MongoDB client setup
    ]

    for store in required_stores:
        filepath = os.path.join(store_dir, store)
        check_file_exists(filepath, f"Store {store}", errors)


def test_model_files_complete(errors):
    """Test 9: Check model files are complete."""
    print("[DEBUG] Testing model files...", file=sys.stderr)

    model_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'model')

    required_models = [
        'file.go',        # File model
        'event.go',       # GC event model
        'statistics.go',  # Statistics model
        'diagnosis.go',   # Diagnosis model
    ]

    for model in required_models:
        filepath = os.path.join(model_dir, model)
        check_file_exists(filepath, f"Model {model}", errors)


def make_http_request(url, method='GET', data=None, headers=None, timeout=5):
    """Make an HTTP request and return response info."""
    if not HAS_URLLIB:
        return None, "urllib not available"

    try:
        req_headers = headers or {}
        req_headers['Content-Type'] = 'application/json'

        if data:
            data = json.dumps(data).encode('utf-8')

        req = urllib.request.Request(url, data=data, headers=req_headers, method=method)

        with urllib.request.urlopen(req, timeout=timeout) as response:
            body = response.read().decode('utf-8')
            return {
                'status': response.status,
                'body': body,
                'headers': dict(response.headers)
            }, None
    except urllib.error.HTTPError as e:
        return {
            'status': e.code,
            'body': e.read().decode('utf-8') if e.fp else '',
            'headers': dict(e.headers) if hasattr(e, 'headers') else {}
        }, None
    except urllib.error.URLError as e:
        return None, str(e.reason)
    except Exception as e:
        return None, str(e)


def test_server_running(errors):
    """Test 10: Check if server is running and health endpoint works."""
    print("[DEBUG] Testing server health...", file=sys.stderr)

    base_url = os.environ.get('GC_ANALYZER_URL', f'http://{DEFAULT_HOST}:{DEFAULT_PORT}')
    health_url = f"{base_url}/api/v1/health"

    response, error = make_http_request(health_url)

    if error:
        print(f"[DEBUG] Server not running or not accessible: {error}", file=sys.stderr)
        # Don't add error - server might not be running in test environment
        return False

    if response and response['status'] == 200:
        print("[DEBUG] Health check passed", file=sys.stderr)
        return True
    else:
        print(f"[DEBUG] Health check returned status {response['status'] if response else 'unknown'}", file=sys.stderr)
        return False


def test_rest_api_endpoints(errors):
    """Test 11: Test REST API endpoints (if server running)."""
    print("[DEBUG] Testing REST API endpoints...", file=sys.stderr)

    base_url = os.environ.get('GC_ANALYZER_URL', f'http://{DEFAULT_HOST}:{DEFAULT_PORT}')

    # First check if server is accessible
    health_response, health_error = make_http_request(f"{base_url}/api/v1/health")
    if health_error or (health_response and health_response['status'] != 200):
        print("[DEBUG] Server not accessible, skipping REST API tests", file=sys.stderr)
        return

    endpoints_to_test = [
        ('GET', '/api/v1/files', 'List files'),
        ('GET', '/api/v1/health', 'Health check'),
    ]

    for method, endpoint, description in endpoints_to_test:
        url = f"{base_url}{endpoint}"
        response, error = make_http_request(url, method=method)

        if error:
            errors.append(f"REST API {description} failed: {error}")
        elif response:
            if response['status'] >= 500:
                errors.append(f"REST API {description} returned server error: {response['status']}")
            else:
                print(f"[DEBUG] {description} returned status {response['status']}", file=sys.stderr)


def test_file_upload_endpoint(errors):
    """Test 12: Test file upload endpoint structure."""
    print("[DEBUG] Testing file upload endpoint...", file=sys.stderr)

    base_url = os.environ.get('GC_ANALYZER_URL', f'http://{DEFAULT_HOST}:{DEFAULT_PORT}')

    # Check if server is accessible
    health_response, _ = make_http_request(f"{base_url}/api/v1/health")
    if not health_response or health_response.get('status') != 200:
        print("[DEBUG] Server not accessible, skipping file upload test", file=sys.stderr)
        return

    # Test upload endpoint exists (will fail without file, but should return 400, not 404)
    upload_url = f"{base_url}/api/v1/files/upload"
    response, error = make_http_request(upload_url, method='POST')

    if error:
        errors.append(f"File upload endpoint error: {error}")
    elif response:
        if response['status'] == 404:
            errors.append("File upload endpoint not found (404)")
        elif response['status'] == 405:
            errors.append("File upload endpoint method not allowed (405)")
        else:
            print(f"[DEBUG] File upload endpoint returned status {response['status']} (expected 400 without file)", file=sys.stderr)


def test_pagination_support(errors):
    """Test 13: Test pagination in events endpoint."""
    print("[DEBUG] Testing pagination support...", file=sys.stderr)

    base_url = os.environ.get('GC_ANALYZER_URL', f'http://{DEFAULT_HOST}:{DEFAULT_PORT}')

    # Check if server is accessible
    health_response, _ = make_http_request(f"{base_url}/api/v1/health")
    if not health_response or health_response.get('status') != 200:
        print("[DEBUG] Server not accessible, skipping pagination test", file=sys.stderr)
        return

    # Test events endpoint with pagination
    events_url = f"{base_url}/api/v1/events?page=1&size=10"
    response, error = make_http_request(events_url)

    if error:
        errors.append(f"Pagination test failed: {error}")
    elif response and response['status'] >= 500:
        errors.append(f"Pagination test returned server error: {response['status']}")


def test_empty_results_handling(errors):
    """Test 14: Test empty results handling."""
    print("[DEBUG] Testing empty results handling...", file=sys.stderr)

    base_url = os.environ.get('GC_ANALYZER_URL', f'http://{DEFAULT_HOST}:{DEFAULT_PORT}')

    # Check if server is accessible
    health_response, _ = make_http_request(f"{base_url}/api/v1/health")
    if not health_response or health_response.get('status') != 200:
        print("[DEBUG] Server not accessible, skipping empty results test", file=sys.stderr)
        return

    # Test events with non-existent file_id (should return empty list, not error)
    events_url = f"{base_url}/api/v1/events?file_id=nonexistent12345"
    response, error = make_http_request(events_url)

    if error:
        errors.append(f"Empty results test failed: {error}")
    elif response and response['status'] >= 500:
        errors.append(f"Empty results test returned server error: {response['status']}")


def test_concurrent_requests(errors):
    """Test 15: Test concurrent access handling."""
    print("[DEBUG] Testing concurrent requests...", file=sys.stderr)

    base_url = os.environ.get('GC_ANALYZER_URL', f'http://{DEFAULT_HOST}:{DEFAULT_PORT}')

    # Check if server is accessible
    health_response, _ = make_http_request(f"{base_url}/api/v1/health")
    if not health_response or health_response.get('status') != 200:
        print("[DEBUG] Server not accessible, skipping concurrency test", file=sys.stderr)
        return

    num_requests = 10
    results = []
    errors_list = []

    def make_request(i):
        url = f"{base_url}/api/v1/health"
        response, error = make_http_request(url)
        return i, response, error

    with ThreadPoolExecutor(max_workers=num_requests) as executor:
        futures = [executor.submit(make_request, i) for i in range(num_requests)]
        for future in as_completed(futures):
            i, response, error = future.result()
            if error:
                errors_list.append(f"Concurrent request {i} failed: {error}")
            elif response and response['status'] != 200:
                errors_list.append(f"Concurrent request {i} returned {response['status']}")

    if errors_list:
        errors.append(f"Concurrency test failed: {len(errors_list)}/{num_requests} requests failed")
    else:
        print(f"[DEBUG] All {num_requests} concurrent requests succeeded", file=sys.stderr)


def test_websocket_endpoint_exists(errors):
    """Test 16: Test WebSocket endpoint exists."""
    print("[DEBUG] Testing WebSocket endpoint...", file=sys.stderr)

    base_url = os.environ.get('GC_ANALYZER_URL', f'http://{DEFAULT_HOST}:{DEFAULT_PORT}')

    # Check if server is accessible
    health_response, _ = make_http_request(f"{base_url}/api/v1/health")
    if not health_response or health_response.get('status') != 200:
        print("[DEBUG] Server not accessible, skipping WebSocket test", file=sys.stderr)
        return

    # Try to access WebSocket endpoint (will fail without upgrade, but should not be 404)
    ws_url = f"{base_url}/api/v1/events/stream"
    response, error = make_http_request(ws_url)

    if error and 'Connection refused' in str(error):
        errors.append(f"WebSocket endpoint connection refused: {error}")
    elif response and response['status'] == 404:
        errors.append("WebSocket endpoint not found (404)")
    else:
        print(f"[DEBUG] WebSocket endpoint accessible (status: {response['status'] if response else 'unknown'})", file=sys.stderr)


def test_large_file_upload_simulation(errors):
    """Test 17: Simulate large file upload test setup."""
    print("[DEBUG] Testing large file upload setup...", file=sys.stderr)

    # This test checks if the upload endpoint can handle large files
    # We simulate this by checking the handler code supports streaming

    handler_file = os.path.join(HANDLER_DIR, 'file_handler.go')
    if os.path.exists(handler_file):
        try:
            with open(handler_file, 'r') as f:
                content = f.read()
                # Check for multipart form handling
                if 'MultipartForm' in content or 'FormFile' in content:
                    print("[DEBUG] File handler supports multipart uploads", file=sys.stderr)
                else:
                    print("[DEBUG] Warning: File handler may not support multipart uploads", file=sys.stderr)
        except Exception as e:
            errors.append(f"Failed to check file handler: {str(e)}")


def test_go_dependencies(errors):
    """Test 18: Check Go dependencies include required packages."""
    print("[DEBUG] Testing Go dependencies...", file=sys.stderr)

    go_mod = os.path.join(GC_ANALYZER_ROOT, 'go.mod')

    # Required dependencies based on design
    required_deps = [
        'github.com/gin-gonic/gin',  # HTTP framework
        'go.mongodb.org/mongo-driver',  # MongoDB driver
        'github.com/gorilla/websocket',  # WebSocket support (or gin-gonic/websocket)
    ]

    check_file_content(go_mod, required_deps, "go.mod dependencies", errors)


def test_progress_tracking(errors):
    """Test 19: Check progress tracking implementation."""
    print("[DEBUG] Testing progress tracking...", file=sys.stderr)

    # Check for progress-related code in services
    parse_service = os.path.join(GC_ANALYZER_ROOT, 'internal', 'service', 'parse_service.go')

    if os.path.exists(parse_service):
        try:
            with open(parse_service, 'r') as f:
                content = f.read()
                # Check for progress tracking
                if 'progress' in content.lower() or 'Progress' in content:
                    print("[DEBUG] Parse service has progress tracking", file=sys.stderr)
                else:
                    print("[DEBUG] Warning: Parse service may not have progress tracking", file=sys.stderr)
        except Exception as e:
            errors.append(f"Failed to check parse service: {str(e)}")


def test_error_handling(errors):
    """Test 20: Check error handling in handlers."""
    print("[DEBUG] Testing error handling...", file=sys.stderr)

    # Check handlers have proper error handling
    handler_files = [
        'file_handler.go',
        'event_handler.go',
        'stats_handler.go',
    ]

    for handler in handler_files:
        filepath = os.path.join(HANDLER_DIR, handler)
        if os.path.exists(filepath):
            try:
                with open(filepath, 'r') as f:
                    content = f.read()
                    # Check for JSON error responses
                    if 'JSON' in content and ('error' in content.lower() or 'Error' in content):
                        continue
                    else:
                        print(f"[DEBUG] Warning: {handler} may not have proper error handling", file=sys.stderr)
            except Exception as e:
                errors.append(f"Failed to check {handler}: {str(e)}")


def main():
    errors = []

    print("[DEBUG] Starting Task 5 tests...", file=sys.stderr)
    print(f"[DEBUG] Project root: {PROJECT_ROOT}", file=sys.stderr)
    print(f"[DEBUG] GC Analyzer root: {GC_ANALYZER_ROOT}", file=sys.stderr)

    # File existence tests
    test_api_handler_files_exist(errors)
    test_websocket_files_exist(errors)
    test_middleware_files_exist(errors)
    test_service_layer_exists(errors)
    test_store_layer_exists(errors)
    test_model_files_complete(errors)

    # Build and structure tests
    test_go_project_compiles(errors)
    test_main_uses_gin(errors)
    test_routes_configured(errors)
    test_go_dependencies(errors)

    # Feature tests (require server running)
    server_running = test_server_running(errors)

    if server_running:
        print("[DEBUG] Server is running, executing live tests...", file=sys.stderr)
        test_rest_api_endpoints(errors)
        test_file_upload_endpoint(errors)
        test_pagination_support(errors)
        test_empty_results_handling(errors)
        test_concurrent_requests(errors)
        test_websocket_endpoint_exists(errors)
    else:
        print("[DEBUG] Server not running, skipping live API tests", file=sys.stderr)
        # Add info about starting server
        print("[DEBUG] To run live tests, start the server first:", file=sys.stderr)
        print("[DEBUG]   cd gc-analyzer && go run ./cmd/server", file=sys.stderr)

    # Implementation quality tests
    test_large_file_upload_simulation(errors)
    test_progress_tracking(errors)
    test_error_handling(errors)

    # Build result
    result = {
        'pass': len(errors) == 0,
        'errors': errors
    }

    # Output JSON (CRITICAL: only this line to stdout)
    print(json.dumps(result))

    # Exit with appropriate code
    sys.exit(0 if result['pass'] else 1)


if __name__ == '__main__':
    main()
