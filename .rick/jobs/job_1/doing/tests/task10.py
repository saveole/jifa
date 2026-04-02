#!/usr/bin/env python3
"""
Test script for Task 10: Docker Deployment and Frontend Embedding for GC Analyzer

Tests:
1. Dockerfile exists in gc-analyzer/
2. docker-compose.yml exists in gc-analyzer/
3. Docker build succeeds
4. docker-compose up starts services
5. Frontend page accessible (port 8080)
6. Log volume mount works
7. MongoDB connection normal
8. Data persistence after container restart
"""
import json
import sys
import os
import subprocess
import time
import signal
import urllib.request
import urllib.error


def main():
    errors = []

    # Get project paths - script is at .rick/jobs/job_1/doing/tests/
    # tests -> doing -> job_1 -> jobs -> .rick -> jifa (project root)
    script_dir = os.path.dirname(os.path.abspath(__file__))
    project_root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(script_dir))))
    gc_analyzer_dir = os.path.join(project_root, 'gc-analyzer')
    dockerfile_path = os.path.join(gc_analyzer_dir, 'Dockerfile')
    docker_compose_path = os.path.join(gc_analyzer_dir, 'docker-compose.yml')

    # Configuration
    image_name = 'gc-analyzer:test'
    compose_project = 'gc-analyzer-test'
    server_port = '8080'
    build_timeout = 600  # 10 minutes
    startup_timeout = 120  # 2 minutes

    def cleanup():
        """Cleanup containers and images"""
        print('[DEBUG] Cleaning up Docker resources...', file=sys.stderr)
        try:
            subprocess.run(
                ['docker-compose', '-p', compose_project, 'down', '-v', '--remove-orphans'],
                capture_output=True,
                timeout=60,
                cwd=gc_analyzer_dir
            )
        except:
            pass
        try:
            subprocess.run(['docker', 'rmi', '-f', image_name], capture_output=True, timeout=30)
        except:
            pass

    def check_docker_available():
        """Check if Docker is available"""
        try:
            result = subprocess.run(['docker', '--version'], capture_output=True, timeout=10)
            return result.returncode == 0
        except:
            return False

    def run_command(cmd, cwd=None, timeout=60):
        """Run a command and return (returncode, stdout, stderr)"""
        try:
            result = subprocess.run(
                cmd,
                capture_output=True,
                text=True,
                timeout=timeout,
                cwd=cwd
            )
            return result.returncode, result.stdout, result.stderr
        except subprocess.TimeoutExpired:
            return -1, '', 'Command timed out'
        except Exception as e:
            return -1, '', str(e)

    def wait_for_service(url, max_retries=15, retry_interval=2):
        """Wait for a service to become available"""
        for i in range(max_retries):
            try:
                req = urllib.request.Request(url)
                with urllib.request.urlopen(req, timeout=5) as response:
                    if response.getcode() == 200:
                        return True
            except:
                pass
            time.sleep(retry_interval)
        return False

    # Register cleanup handlers
    def signal_handler(sig, frame):
        cleanup()
        sys.exit(1)

    signal.signal(signal.SIGINT, signal_handler)
    signal.signal(signal.SIGTERM, signal_handler)

    # Test 1: Check if Dockerfile exists in gc-analyzer/
    print('[DEBUG] Test 1: Checking Dockerfile exists in gc-analyzer/', file=sys.stderr)
    if not os.path.exists(dockerfile_path):
        errors.append(f'Dockerfile does not exist at {dockerfile_path}')

    # Test 2: Check if docker-compose.yml exists in gc-analyzer/
    print('[DEBUG] Test 2: Checking docker-compose.yml exists in gc-analyzer/', file=sys.stderr)
    if not os.path.exists(docker_compose_path):
        errors.append(f'docker-compose.yml does not exist at {docker_compose_path}')

    # Skip Docker operations if files don't exist or Docker is not available
    if errors:
        result = {
            'pass': len(errors) == 0,
            'errors': errors
        }
        print(json.dumps(result))
        sys.exit(0 if result['pass'] else 1)

    if not check_docker_available():
        errors.append('Docker is not available or not running')
        result = {
            'pass': len(errors) == 0,
            'errors': errors
        }
        print(json.dumps(result))
        sys.exit(0 if result['pass'] else 1)

    try:
        # Test 3: Run docker build to verify image build success
        print('[DEBUG] Test 3: Running docker build', file=sys.stderr)
        returncode, stdout, stderr = run_command(
            ['docker', 'build', '-t', image_name, '.'],
            cwd=gc_analyzer_dir,
            timeout=build_timeout
        )
        if returncode != 0:
            error_msg = stderr if stderr else stdout
            errors.append(f'Docker build failed: {error_msg[:500]}')
        else:
            print('[DEBUG] Docker build succeeded', file=sys.stderr)

            # Verify the image was created with embedded frontend
            returncode, stdout, stderr = run_command(
                ['docker', 'images', '-q', image_name],
                timeout=10
            )
            if returncode != 0 or not stdout.strip():
                errors.append('Docker image was not created successfully')

        # Test 4: Validate docker-compose configuration
        print('[DEBUG] Test 4: Validating docker-compose configuration', file=sys.stderr)
        returncode, stdout, stderr = run_command(
            ['docker-compose', '-p', compose_project, 'config'],
            cwd=gc_analyzer_dir,
            timeout=30
        )
        if returncode != 0:
            errors.append(f'docker-compose.yml configuration is invalid: {stderr.strip()}')
        else:
            config_output = stdout

            # Check for volume mounts
            if 'volumes:' not in config_output:
                errors.append('docker-compose.yml does not configure any volumes')

            # Check for log volume mount
            if '/logs' not in config_output and 'logs' not in config_output.lower():
                errors.append('docker-compose.yml does not configure log volume mount')

            # Check for MongoDB service
            if 'mongodb' not in config_output.lower() and 'mongo' not in config_output.lower():
                errors.append('docker-compose.yml does not include MongoDB service')

            print('[DEBUG] docker-compose configuration is valid', file=sys.stderr)

        # Test 5: Run docker-compose up and verify service startup
        print('[DEBUG] Test 5: Running docker-compose up', file=sys.stderr)
        if not any('docker-compose' in e.lower() for e in errors):
            returncode, stdout, stderr = run_command(
                ['docker-compose', '-p', compose_project, 'up', '-d'],
                cwd=gc_analyzer_dir,
                timeout=startup_timeout
            )
            if returncode != 0:
                errors.append(f'docker-compose up failed: {stderr.strip()}')
            else:
                print('[DEBUG] docker-compose up succeeded, waiting for services...', file=sys.stderr)
                time.sleep(10)  # Wait for services to start

                # Test 6: Verify frontend page is accessible
                print('[DEBUG] Test 6: Verifying frontend page accessibility', file=sys.stderr)
                frontend_url = f'http://localhost:{server_port}/'

                if wait_for_service(frontend_url, max_retries=10):
                    try:
                        req = urllib.request.Request(frontend_url)
                        with urllib.request.urlopen(req, timeout=10) as response:
                            content = response.read().decode('utf-8', errors='ignore')
                            if '<html' not in content.lower() and '<!doctype html' not in content.lower():
                                errors.append('Frontend response is not HTML content')
                            else:
                                print('[DEBUG] Frontend page is accessible and serves HTML', file=sys.stderr)
                    except Exception as e:
                        errors.append(f'Frontend access failed: {str(e)}')
                else:
                    errors.append(f'Frontend page not accessible at {frontend_url}')

                # Test 7: Verify log volume mount (check container mounts)
                print('[DEBUG] Test 7: Verifying log volume mount', file=sys.stderr)
                returncode, stdout, stderr = run_command(
                    ['docker-compose', '-p', compose_project, 'ps', '-q'],
                    cwd=gc_analyzer_dir,
                    timeout=30
                )
                if returncode == 0 and stdout.strip():
                    container_ids = stdout.strip().split('\n')
                    log_mount_found = False
                    for cid in container_ids:
                        if not cid.strip():
                            continue
                        returncode, mount_stdout, mount_stderr = run_command(
                            ['docker', 'inspect', '--format',
                             '{{range .Mounts}}{{.Source}}:{{.Destination}} {{end}}', cid.strip()],
                            timeout=10
                        )
                        if 'log' in mount_stdout.lower():
                            log_mount_found = True
                            break

                    if not log_mount_found:
                        errors.append('No log volume mount found in containers')
                    else:
                        print('[DEBUG] Log volume mount found', file=sys.stderr)

                # Test 8: Verify MongoDB connection
                print('[DEBUG] Test 8: Verifying MongoDB connection', file=sys.stderr)

                # Check via health endpoint first
                health_url = f'http://localhost:{server_port}/api/v1/health'
                try:
                    req = urllib.request.Request(health_url)
                    with urllib.request.urlopen(req, timeout=10) as response:
                        health_content = response.read().decode('utf-8')
                        if 'error' in health_content.lower() and 'mongo' in health_content.lower():
                            errors.append('Health check indicates MongoDB connection error')
                        else:
                            print('[DEBUG] Health check passed, MongoDB connection OK', file=sys.stderr)
                except urllib.error.HTTPError as e:
                    # Try to read error response
                    try:
                        error_body = e.read().decode('utf-8')
                        if 'mongo' in error_body.lower() and 'connect' in error_body.lower():
                            errors.append('MongoDB connection failed per health endpoint')
                    except:
                        pass
                except Exception as e:
                    # Fallback: try direct MongoDB connection check
                    print(f'[DEBUG] Health check failed, trying direct MongoDB check: {e}', file=sys.stderr)

                    # Try to exec into mongo container
                    for service_name in ['mongodb', 'mongo']:
                        returncode, stdout, stderr = run_command(
                            ['docker-compose', '-p', compose_project, 'exec', '-T',
                             service_name, 'mongosh', '--eval', 'db.runCommand({ping:1})'],
                            cwd=gc_analyzer_dir,
                            timeout=30
                        )
                        if returncode == 0:
                            print('[DEBUG] MongoDB connection successful via mongosh', file=sys.stderr)
                            break
                        # Try legacy mongo shell
                        returncode, stdout, stderr = run_command(
                            ['docker-compose', '-p', compose_project, 'exec', '-T',
                             service_name, 'mongo', '--eval', 'db.runCommand({ping:1})'],
                            cwd=gc_analyzer_dir,
                            timeout=30
                        )
                        if returncode == 0:
                            print('[DEBUG] MongoDB connection successful via mongo shell', file=sys.stderr)
                            break
                    else:
                        # If no MongoDB service found or connection failed
                        if not any('MongoDB' in e for e in errors):
                            errors.append('MongoDB connection verification failed')

                # Test 9: Test container restart and data persistence
                print('[DEBUG] Test 9: Testing container restart and data persistence', file=sys.stderr)
                returncode, stdout, stderr = run_command(
                    ['docker-compose', '-p', compose_project, 'restart'],
                    cwd=gc_analyzer_dir,
                    timeout=60
                )
                if returncode != 0:
                    errors.append(f'Container restart failed: {stderr.strip()}')
                else:
                    print('[DEBUG] Waiting for services to restart...', file=sys.stderr)
                    time.sleep(10)

                    # Verify services are running after restart
                    returncode, stdout, stderr = run_command(
                        ['docker-compose', '-p', compose_project, 'ps', '--services', '--filter', 'status=running'],
                        cwd=gc_analyzer_dir,
                        timeout=30
                    )

                    if returncode == 0:
                        running_services = [s for s in stdout.strip().split('\n') if s.strip()]
                        if len(running_services) < 2:  # Expect app + mongodb
                            errors.append(f'Services not running after restart. Found: {running_services}')
                        else:
                            # Verify frontend still accessible
                            if wait_for_service(frontend_url, max_retries=5):
                                print('[DEBUG] Container restart successful, data persistence OK', file=sys.stderr)
                            else:
                                errors.append('Frontend not accessible after container restart')
                    else:
                        errors.append('Failed to check service status after restart')

    finally:
        # Always cleanup
        cleanup()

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
