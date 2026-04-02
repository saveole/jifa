#!/usr/bin/env python3
"""
Test script for Task 7: 实现前端基础框架和布局
Tests Vue 3 frontend project setup, dependencies, layout, WebSocket, and state management.
"""
import json
import sys
import os
import subprocess
import re

def main():
    errors = []

    # Get project paths
    # Script is at: /home/ant/code/java/jifa/.rick/jobs/job_1/doing/tests/task7.py
    # Project root is: /home/ant/code/java/jifa
    script_dir = os.path.dirname(os.path.abspath(__file__))
    # Navigate up: tests -> doing -> job_1 -> jobs -> .rick -> jifa (project root)
    project_root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(script_dir)))))
    frontend_dir = os.path.join(project_root, 'gc-analyzer', 'frontend')

    # Debug output to stderr
    def debug(msg):
        print(f"[DEBUG] {msg}", file=sys.stderr)

    debug(f"Project root: {project_root}")
    debug(f"Frontend dir: {frontend_dir}")

    # ========== Test 1: Check frontend directory exists ==========
    if not os.path.isdir(frontend_dir):
        errors.append(f"Frontend directory does not exist: {frontend_dir}")
        # Cannot continue without frontend directory
        result = {'pass': False, 'errors': errors}
        print(json.dumps(result))
        sys.exit(1)

    # ========== Test 2: Check package.json exists and has required dependencies ==========
    package_json_path = os.path.join(frontend_dir, 'package.json')
    required_deps = ['vue', 'vite', 'element-plus', 'echarts', 'axios', 'pinia']

    if not os.path.exists(package_json_path):
        errors.append("package.json does not exist in frontend directory")
    else:
        try:
            with open(package_json_path, 'r', encoding='utf-8') as f:
                package_data = json.load(f)

            dependencies = package_data.get('dependencies', {})
            dev_dependencies = package_data.get('devDependencies', {})
            all_deps = {**dependencies, **dev_dependencies}

            for dep in required_deps:
                if dep not in all_deps:
                    errors.append(f"Missing required dependency: {dep}")
        except Exception as e:
            errors.append(f"Failed to parse package.json: {str(e)}")

    # ========== Test 3: Check vite.config exists ==========
    vite_config_patterns = ['vite.config.ts', 'vite.config.js']
    vite_config_found = False
    for pattern in vite_config_patterns:
        vite_path = os.path.join(frontend_dir, pattern)
        if os.path.exists(vite_path):
            vite_config_found = True
            break

    if not vite_config_found:
        errors.append("Vite config file (vite.config.ts or vite.config.js) not found")

    # ========== Test 4: Check main entry files ==========
    main_ts_path = os.path.join(frontend_dir, 'src', 'main.ts')
    main_js_path = os.path.join(frontend_dir, 'src', 'main.js')

    if not os.path.exists(main_ts_path) and not os.path.exists(main_js_path):
        errors.append("Main entry file (src/main.ts or src/main.js) not found")
    else:
        main_path = main_ts_path if os.path.exists(main_ts_path) else main_js_path
        try:
            with open(main_path, 'r', encoding='utf-8') as f:
                main_content = f.read()

            # Check for Pinia store setup
            if 'pinia' not in main_content.lower():
                errors.append("Pinia store not configured in main entry file")

            # Check for Element Plus
            if 'element-plus' not in main_content.lower() and 'elementplus' not in main_content.lower():
                errors.append("Element Plus not configured in main entry file")
        except Exception as e:
            errors.append(f"Failed to read main entry file: {str(e)}")

    # ========== Test 5: Check App.vue and layout structure ==========
    app_vue_path = os.path.join(frontend_dir, 'src', 'App.vue')
    if not os.path.exists(app_vue_path):
        errors.append("App.vue does not exist")
    else:
        try:
            with open(app_vue_path, 'r', encoding='utf-8') as f:
                app_content = f.read()

            # Check for basic layout structure (sidebar + main content)
            has_sidebar = 'sidebar' in app_content.lower() or 'aside' in app_content.lower() or 'menu' in app_content.lower()
            has_main = 'main' in app_content.lower() or 'content' in app_content.lower()

            if not has_sidebar:
                errors.append("App.vue missing sidebar/aside/menu layout structure")
            if not has_main:
                errors.append("App.vue missing main content layout structure")
        except Exception as e:
            errors.append(f"Failed to read App.vue: {str(e)}")

    # ========== Test 6: Check store directory for Pinia stores ==========
    store_dir = os.path.join(frontend_dir, 'src', 'stores')
    store_alt_dir = os.path.join(frontend_dir, 'src', 'store')

    store_path = store_dir if os.path.isdir(store_dir) else store_alt_dir
    if not os.path.isdir(store_path):
        errors.append("Store directory (src/stores or src/store) not found for Pinia state management")
    else:
        # Check for at least one store file
        store_files = [f for f in os.listdir(store_path) if f.endswith(('.ts', '.js'))]
        if not store_files:
            errors.append("No store files found in store directory")

    # ========== Test 7: Check WebSocket related code ==========
    # Search for WebSocket implementation in src directory
    src_dir = os.path.join(frontend_dir, 'src')
    websocket_found = False
    websocket_files = []

    if os.path.isdir(src_dir):
        for root, dirs, files in os.walk(src_dir):
            for file in files:
                if file.endswith(('.ts', '.js', '.vue')):
                    file_path = os.path.join(root, file)
                    try:
                        with open(file_path, 'r', encoding='utf-8') as f:
                            content = f.read()
                            if 'WebSocket' in content or 'websocket' in content or 'ws://' in content or 'wss://' in content:
                                websocket_found = True
                                websocket_files.append(file_path)
                    except:
                        pass

    if not websocket_found:
        errors.append("WebSocket implementation not found in frontend source code")

    # ========== Test 8: Check for reconnection logic ==========
    reconnection_found = False
    if websocket_files:
        for file_path in websocket_files:
            try:
                with open(file_path, 'r', encoding='utf-8') as f:
                    content = f.read()
                    if 'reconnect' in content.lower() or 'retry' in content.lower() or 'onclose' in content.lower():
                        reconnection_found = True
                        break
            except:
                pass

    if websocket_found and not reconnection_found:
        errors.append("WebSocket reconnection logic not found")

    # ========== Test 9: Check for API error handling ==========
    api_error_handling_found = False
    api_files = []

    if os.path.isdir(src_dir):
        for root, dirs, files in os.walk(src_dir):
            for file in files:
                if file.endswith(('.ts', '.js')):
                    file_path = os.path.join(root, file)
                    try:
                        with open(file_path, 'r', encoding='utf-8') as f:
                            content = f.read()
                            # Check for axios interceptors or error handling
                            if 'axios' in content and ('interceptor' in content.lower() or 'catch' in content or 'error' in content.lower()):
                                api_error_handling_found = True
                                api_files.append(file_path)
                    except:
                        pass

    if not api_error_handling_found:
        errors.append("API error handling (axios interceptors/catch) not found")

    # ========== Test 10: Check for CSS/media queries for responsive design ==========
    responsive_found = False
    css_files = []

    if os.path.isdir(src_dir):
        for root, dirs, files in os.walk(src_dir):
            for file in files:
                if file.endswith(('.css', '.scss', '.less', '.vue')):
                    file_path = os.path.join(root, file)
                    try:
                        with open(file_path, 'r', encoding='utf-8') as f:
                            content = f.read()
                            # Check for media queries or responsive classes
                            if '@media' in content or 'responsive' in content.lower() or 'breakpoint' in content.lower():
                                responsive_found = True
                                css_files.append(file_path)
                    except:
                        pass

    if not responsive_found:
        errors.append("Responsive design (media queries/breakpoints) not found in styles")

    # ========== Test 11: Run npm run build ==========
    try:
        debug("Running npm run build...")
        result = subprocess.run(
            ['npm', 'run', 'build'],
            cwd=frontend_dir,
            capture_output=True,
            text=True,
            timeout=300  # 5 minutes timeout
        )

        if result.returncode != 0:
            # Combine stdout and stderr, look for actual error messages
            full_output = result.stdout + result.stderr
            # Try to find the actual error line
            error_lines = []
            all_relevant_lines = []
            for line in full_output.split('\n'):
                line = line.strip()
                # Skip deprecation warnings
                if 'DEPRECATION' in line or 'deprecation' in line.lower():
                    continue
                # Skip empty lines
                if not line:
                    continue
                all_relevant_lines.append(line)
                # Look for error indicators
                if 'error' in line.lower() or 'failed' in line.lower() or 'not found' in line.lower():
                    error_lines.append(line)

            if error_lines:
                error_msg = '; '.join(error_lines[:3])  # Take first 3 error lines
            else:
                # Fall back to last 3 non-empty, non-deprecation lines
                error_msg = '; '.join(all_relevant_lines[-3:]) if all_relevant_lines else "Unknown build error"

            errors.append(f"npm run build failed: {error_msg[:500]}")
        else:
            debug("npm run build succeeded")
    except subprocess.TimeoutExpired:
        errors.append("npm run build timed out after 5 minutes")
    except FileNotFoundError:
        errors.append("npm command not found - Node.js may not be installed")
    except Exception as e:
        errors.append(f"Failed to run npm build: {str(e)}")

    # ========== Test 12: Check build output ==========
    dist_dir = os.path.join(frontend_dir, 'dist')
    if os.path.isdir(dist_dir):
        # Check for index.html in dist
        index_html = os.path.join(dist_dir, 'index.html')
        if not os.path.exists(index_html):
            errors.append("Build output missing index.html")
        else:
            debug("Build output index.html found")

        # Check for assets directory
        assets_dir = os.path.join(dist_dir, 'assets')
        if not os.path.isdir(assets_dir):
            errors.append("Build output missing assets directory")
    else:
        # Only error if build was supposed to succeed
        if not any('npm run build' in err for err in errors):
            errors.append("Build output directory (dist) not found")

    # ========== Build result ==========
    result = {
        'pass': len(errors) == 0,
        'errors': errors
    }

    debug(f"Test result: pass={result['pass']}, errors={len(errors)}")

    # Output JSON (CRITICAL: only this line to stdout)
    print(json.dumps(result))

    # Exit with appropriate code
    sys.exit(0 if result['pass'] else 1)

if __name__ == '__main__':
    main()
