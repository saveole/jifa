#!/usr/bin/env python3
"""
Test script for Task 8: 实现前端 Dashboard 和图表组件
Tests Vue 3 frontend chart components, dashboard cards, real-time updates, and responsive design.
"""
import json
import sys
import os
import subprocess
import re

def main():
    errors = []

    # Get project paths
    script_dir = os.path.dirname(os.path.abspath(__file__))
    project_root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(script_dir)))))
    frontend_dir = os.path.join(project_root, 'gc-analyzer', 'frontend')
    src_dir = os.path.join(frontend_dir, 'src')

    # Debug output to stderr
    def debug(msg):
        print(f"[DEBUG] {msg}", file=sys.stderr)

    debug(f"Project root: {project_root}")
    debug(f"Frontend dir: {frontend_dir}")

    # ========== Test 1: Check frontend directory exists ==========
    if not os.path.isdir(frontend_dir):
        errors.append(f"Frontend directory does not exist: {frontend_dir}")
        result = {'pass': False, 'errors': errors}
        print(json.dumps(result))
        sys.exit(1)

    # ========== Test 2: Check ECharts dependency ==========
    package_json_path = os.path.join(frontend_dir, 'package.json')
    echarts_found = False

    if os.path.exists(package_json_path):
        try:
            with open(package_json_path, 'r', encoding='utf-8') as f:
                package_data = json.load(f)
                dependencies = package_data.get('dependencies', {})
                if 'echarts' not in dependencies:
                    errors.append("ECharts dependency not found in package.json")
                else:
                    echarts_found = True
                    debug(f"ECharts version: {dependencies['echarts']}")
        except Exception as e:
            errors.append(f"Failed to parse package.json: {str(e)}")
    else:
        errors.append("package.json not found")

    # ========== Test 3: Check Dashboard view file ==========
    dashboard_path = os.path.join(src_dir, 'views', 'Dashboard.vue')
    file_detail_path = os.path.join(src_dir, 'views', 'FileDetail.vue')

    dashboard_content = ""
    file_detail_content = ""

    if os.path.exists(dashboard_path):
        try:
            with open(dashboard_path, 'r', encoding='utf-8') as f:
                dashboard_content = f.read()
        except Exception as e:
            errors.append(f"Failed to read Dashboard.vue: {str(e)}")
    else:
        debug("Dashboard.vue not found (optional)")

    if os.path.exists(file_detail_path):
        try:
            with open(file_detail_path, 'r', encoding='utf-8') as f:
                file_detail_content = f.read()
        except Exception as e:
            errors.append(f"Failed to read FileDetail.vue: {str(e)}")
    else:
        errors.append("FileDetail.vue not found")

    # ========== Test 4: Check overview cards (Throughput, GC Count, Avg Pause, Health Score) ==========
    combined_content = dashboard_content + file_detail_content
    overview_cards_found = True

    required_stats = ['throughput', 'pauseStats', 'healthScore', 'GC Count']
    stats_found = []

    for stat in required_stats:
        if stat.lower() in combined_content.lower():
            stats_found.append(stat)
            debug(f"Found stat: {stat}")

    if len(stats_found) < 3:
        errors.append(f"Overview cards incomplete. Found: {stats_found}. Expected: Throughput, GC Count, Avg Pause, Health Score")

    # Check for stat-card or stat-value class patterns
    if 'stat-card' not in combined_content and 'stat-value' not in combined_content:
        debug("Warning: stat-card/stat-value classes not found, checking alternative patterns")
        if 'Throughput' not in combined_content or 'Health' not in combined_content:
            errors.append("Overview cards structure not found in Dashboard/FileDetail views")

    # ========== Test 5: Check chart components directory ==========
    components_dir = os.path.join(src_dir, 'components')
    chart_components_found = []
    echarts_imports_found = []

    if os.path.isdir(components_dir):
        # Look for chart-related components
        for root, dirs, files in os.walk(components_dir):
            for file in files:
                if file.endswith('.vue'):
                    file_path = os.path.join(root, file)
                    try:
                        with open(file_path, 'r', encoding='utf-8') as f:
                            content = f.read()
                            # Check for ECharts imports
                            if 'echarts' in content.lower():
                                echarts_imports_found.append(file)
                                chart_components_found.append(file_path)
                                debug(f"Found ECharts in component: {file}")
                    except:
                        pass

    # Check views directory for ECharts usage
    views_dir = os.path.join(src_dir, 'views')
    if os.path.isdir(views_dir):
        for file in os.listdir(views_dir):
            if file.endswith('.vue'):
                file_path = os.path.join(views_dir, file)
                try:
                    with open(file_path, 'r', encoding='utf-8') as f:
                        content = f.read()
                        if 'echarts' in content.lower():
                            echarts_imports_found.append(file)
                            debug(f"Found ECharts in view: {file}")
                except:
                    pass

    if not echarts_imports_found:
        errors.append("No ECharts integration found in any Vue component or view")

    # ========== Test 6: Check for GC timeline chart patterns ==========
    # Look for time series chart patterns (xAxis, time, timeline)
    timeline_patterns = ['xAxis', 'timeline', 'timegraph', 'time-graph', 'timeSeries']
    timeline_found = False

    all_vue_files = []
    if os.path.isdir(components_dir):
        for root, dirs, files in os.walk(components_dir):
            all_vue_files.extend([os.path.join(root, f) for f in files if f.endswith('.vue')])
    if os.path.isdir(views_dir):
        all_vue_files.extend([os.path.join(views_dir, f) for f in os.listdir(views_dir) if f.endswith('.vue')])

    for file_path in all_vue_files:
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
                for pattern in timeline_patterns:
                    if pattern.lower() in content.lower():
                        timeline_found = True
                        debug(f"Found timeline pattern '{pattern}' in {os.path.basename(file_path)}")
                        break
                if timeline_found:
                    break
        except:
            pass

    if not timeline_found:
        debug("Warning: GC timeline chart patterns not explicitly found")

    # ========== Test 7: Check for pause distribution chart patterns ==========
    pause_patterns = ['pause', 'distribution', 'bar', 'histogram']
    pause_chart_found = False

    for file_path in all_vue_files:
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
                if 'pause' in content.lower() and ('distribution' in content.lower() or 'bar' in content.lower() or 'chart' in content.lower()):
                    pause_chart_found = True
                    debug(f"Found pause distribution patterns in {os.path.basename(file_path)}")
                    break
        except:
            pass

    # Check in statistics store for pauseStats
    stores_dir = os.path.join(src_dir, 'stores')
    if os.path.isdir(stores_dir):
        for file in os.listdir(stores_dir):
            if file.endswith('.ts'):
                try:
                    with open(os.path.join(stores_dir, file), 'r', encoding='utf-8') as f:
                        content = f.read()
                        if 'pauseStats' in content or 'PauseStatistics' in content:
                            pause_chart_found = True
                            debug(f"Found pauseStats in store: {file}")
                except:
                    pass

    if not pause_chart_found:
        debug("Warning: Pause distribution chart patterns not found")

    # ========== Test 8: Check for memory trend chart patterns ==========
    memory_patterns = ['memory', 'heap', 'young', 'old', 'metaspace']
    memory_chart_found = False

    for file_path in all_vue_files:
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
                memory_matches = sum(1 for p in memory_patterns if p.lower() in content.lower())
                if memory_matches >= 2:
                    memory_chart_found = True
                    debug(f"Found memory trend patterns in {os.path.basename(file_path)}")
                    break
        except:
            pass

    # Check in types for MemoryStatistics
    types_dir = src_dir
    if os.path.isdir(types_dir):
        for file in os.listdir(types_dir):
            if file.endswith('.ts'):
                try:
                    with open(os.path.join(types_dir, file), 'r', encoding='utf-8') as f:
                        content = f.read()
                        if 'MemoryStatistics' in content or 'memoryStats' in content:
                            memory_chart_found = True
                            debug(f"Found memoryStats in types: {file}")
                except:
                    pass

    if not memory_chart_found:
        debug("Warning: Memory trend chart patterns not found")

    # ========== Test 9: Check for real-time update support (WebSocket) ==========
    websocket_found = False
    websocket_file = os.path.join(src_dir, 'composables', 'useWebSocket.ts')

    if os.path.exists(websocket_file):
        try:
            with open(websocket_file, 'r', encoding='utf-8') as f:
                ws_content = f.read()
                if 'WebSocket' in ws_content or 'websocket' in ws_content:
                    websocket_found = True
                    debug("WebSocket composable found")

                    # Check for reconnection support
                    if 'reconnect' not in ws_content.lower():
                        errors.append("WebSocket composable missing reconnection logic")
        except Exception as e:
            errors.append(f"Failed to read useWebSocket.ts: {str(e)}")
    else:
        # Search for WebSocket in any file
        for root, dirs, files in os.walk(src_dir):
            for file in files:
                if file.endswith(('.ts', '.js', '.vue')):
                    try:
                        with open(os.path.join(root, file), 'r', encoding='utf-8') as f:
                            if 'WebSocket' in f.read():
                                websocket_found = True
                                debug(f"Found WebSocket in {file}")
                                break
                    except:
                        pass

    if not websocket_found:
        errors.append("WebSocket implementation not found for real-time updates")

    # ========== Test 10: Check for chart resize/responsive handling ==========
    resize_found = False
    responsive_found = False

    for file_path in all_vue_files:
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
                # Check for resize handler
                if 'resize' in content.lower() and ('chart' in content.lower() or 'echarts' in content.lower()):
                    resize_found = True
                    debug(f"Found resize handler in {os.path.basename(file_path)}")
                # Check for window resize listener
                if 'window.addEventListener' in content and 'resize' in content:
                    resize_found = True
        except:
            pass

    # Check for responsive CSS (media queries)
    styles_dir = os.path.join(src_dir, 'styles')
    style_files = []

    if os.path.isdir(styles_dir):
        style_files = [os.path.join(styles_dir, f) for f in os.listdir(styles_dir) if f.endswith(('.css', '.scss', '.sass', '.less'))]

    # Also check Vue files for style sections with media queries
    for file_path in all_vue_files:
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
                if '@media' in content:
                    responsive_found = True
                    debug(f"Found responsive styles in {os.path.basename(file_path)}")
        except:
            pass

    for style_file in style_files:
        try:
            with open(style_file, 'r', encoding='utf-8') as f:
                if '@media' in f.read():
                    responsive_found = True
                    debug(f"Found responsive styles in {os.path.basename(style_file)}")
                    break
        except:
            pass

    if not resize_found:
        debug("Warning: Chart resize handler not found")

    if not responsive_found:
        debug("Warning: Responsive CSS (@media queries) not found")

    # ========== Test 11: Check for chart interaction support (zoom, tooltip, legend) ==========
    interaction_patterns = ['tooltip', 'legend', 'dataZoom', 'brush', 'toolbox']
    interactions_found = []

    for file_path in all_vue_files:
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
                for pattern in interaction_patterns:
                    if pattern.lower() in content.lower():
                        interactions_found.append(pattern)
        except:
            pass

    if len(interactions_found) < 2:
        debug(f"Warning: Limited chart interaction patterns found: {interactions_found}")

    # ========== Test 12: Check statistics store for chart data ==========
    stats_store_path = os.path.join(stores_dir, 'statistics.ts') if os.path.isdir(stores_dir) else None

    if stats_store_path and os.path.exists(stats_store_path):
        try:
            with open(stats_store_path, 'r', encoding='utf-8') as f:
                stats_content = f.read()

            # Check for required statistics
            required_store_content = ['throughput', 'pause', 'memory']
            store_stats_found = [s for s in required_store_content if s.lower() in stats_content.lower()]

            if len(store_stats_found) < 2:
                errors.append(f"Statistics store missing required data: found {store_stats_found}")
            else:
                debug(f"Statistics store has required data: {store_stats_found}")
        except Exception as e:
            errors.append(f"Failed to read statistics store: {str(e)}")

    # ========== Test 13: Check types for chart data structures ==========
    types_path = os.path.join(src_dir, 'types', 'index.ts')
    if os.path.exists(types_path):
        try:
            with open(types_path, 'r', encoding='utf-8') as f:
                types_content = f.read()

            # Check for GCModel with required fields
            if 'GCModel' in types_content or 'GCStatistics' in types_content:
                debug("GC data model types found")

                # Check for required chart data fields
                required_fields = ['throughput', 'pause', 'memory']
                fields_found = [f for f in required_fields if f.lower() in types_content.lower()]

                if len(fields_found) < 2:
                    errors.append(f"Type definitions missing required chart data fields: {fields_found}")
            else:
                debug("Warning: GCModel type not found in types/index.ts")
        except Exception as e:
            errors.append(f"Failed to read types/index.ts: {str(e)}")

    # ========== Test 14: Run npm run build ==========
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
            full_output = result.stdout + result.stderr
            error_lines = []
            for line in full_output.split('\n'):
                line = line.strip()
                if 'DEPRECATION' in line or 'deprecation' in line.lower():
                    continue
                if not line:
                    continue
                if 'error' in line.lower() or 'failed' in line.lower() or 'not found' in line.lower():
                    error_lines.append(line)

            if error_lines:
                error_msg = '; '.join(error_lines[:3])
            else:
                relevant_lines = [l for l in full_output.split('\n') if l.strip() and 'DEPRECATION' not in l]
                error_msg = '; '.join(relevant_lines[-3:]) if relevant_lines else "Unknown build error"

            errors.append(f"npm run build failed: {error_msg[:500]}")
        else:
            debug("npm run build succeeded")
    except subprocess.TimeoutExpired:
        errors.append("npm run build timed out after 5 minutes")
    except FileNotFoundError:
        errors.append("npm command not found - Node.js may not be installed")
    except Exception as e:
        errors.append(f"Failed to run npm build: {str(e)}")

    # ========== Test 15: Verify build output ==========
    dist_dir = os.path.join(frontend_dir, 'dist')
    if os.path.isdir(dist_dir):
        index_html = os.path.join(dist_dir, 'index.html')
        if not os.path.exists(index_html):
            errors.append("Build output missing index.html")
        else:
            debug("Build output index.html found")

        assets_dir = os.path.join(dist_dir, 'assets')
        if not os.path.isdir(assets_dir):
            errors.append("Build output missing assets directory")
        else:
            # Check for JS files with echarts
            js_files = [f for f in os.listdir(assets_dir) if f.endswith('.js')]
            if not js_files:
                errors.append("Build output missing JS files")
    else:
        if not any('npm run build' in err for err in errors):
            errors.append("Build output directory (dist) not found")

    # ========== Build result ==========
    result = {
        'pass': len(errors) == 0,
        'errors': errors
    }

    debug(f"Test result: pass={result['pass']}, errors={len(errors)}")
    if errors:
        for err in errors:
            debug(f"  Error: {err}")

    # Output JSON (CRITICAL: only this line to stdout)
    print(json.dumps(result))

    # Exit with appropriate code
    sys.exit(0 if result['pass'] else 1)

if __name__ == '__main__':
    main()
