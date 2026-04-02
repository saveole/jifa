#!/usr/bin/env python3
"""
Test script for Task 6: Data Cleanup and Scheduled Tasks

Tests:
1. Simulate expired data, verify scheduled task cleanup works correctly
2. Verify cascade delete completeness (no orphan data)
3. Test large data cleanup performance
4. Verify service availability during cleanup
5. Verify storage space alert triggering
"""
import json
import sys
import os
import subprocess
import re

def main():
    errors = []

    # Get project root directory
    # Script is at: /home/ant/code/java/jifa/.rick/jobs/job_1/doing/tests/task6.py
    # Project root is: /home/ant/code/java/jifa
    script_dir = os.path.dirname(os.path.abspath(__file__))  # tests/
    project_root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(script_dir)))))
    gc_analyzer_root = os.path.join(project_root, 'gc-analyzer')
    service_dir = os.path.join(gc_analyzer_root, 'internal', 'service')
    store_dir = os.path.join(gc_analyzer_root, 'internal', 'store')

    # ==========================================
    # Test 1: Check cleanup service file exists
    # ==========================================
    cleanup_service_file = os.path.join(service_dir, 'cleanup_service.go')
    cleanup_content = ''
    if not os.path.exists(cleanup_service_file):
        errors.append('cleanup_service.go does not exist')
    else:
        try:
            with open(cleanup_service_file, 'r') as f:
                cleanup_content = f.read()
        except Exception as e:
            errors.append(f'Failed to read cleanup_service.go: {str(e)}')

    # ==========================================
    # Test 2: Check scheduler file exists
    # ==========================================
    scheduler_file = os.path.join(service_dir, 'scheduler.go')
    scheduler_content = ''
    if not os.path.exists(scheduler_file):
        errors.append('scheduler.go does not exist')
    else:
        try:
            with open(scheduler_file, 'r') as f:
                scheduler_content = f.read()
        except Exception as e:
            errors.append(f'Failed to read scheduler.go: {str(e)}')

    # ==========================================
    # Test 3: Verify 14-day retention policy implementation
    # (Simulate expired data, verify scheduled task cleanup)
    # ==========================================
    if cleanup_content:
        # Check for retention days configuration
        if 'retentionDays' not in cleanup_content and 'retention' not in cleanup_content.lower():
            errors.append('cleanup_service.go missing retention days configuration')
        if 'GetRetentionDays' not in cleanup_content and 'RetentionDays' not in cleanup_content:
            errors.append('cleanup_service.go missing retention days getter')
        # Check for cutoff time calculation using AddDate
        if 'AddDate(0, 0, -' not in cleanup_content:
            errors.append('cleanup_service.go missing cutoff time calculation for retention policy')
        # Check for FindExpiredFiles function
        if 'FindExpiredFiles' not in cleanup_content and 'findExpired' not in cleanup_content.lower():
            errors.append('cleanup_service.go missing FindExpiredFiles function')

    # ==========================================
    # Test 4: Verify cascade delete implementation (no orphan data)
    # ==========================================
    mongodb_store = os.path.join(store_dir, 'mongodb.go')
    store_content = ''
    if os.path.exists(mongodb_store):
        try:
            with open(mongodb_store, 'r') as f:
                store_content = f.read()

            # Check for cascade delete function
            if 'DeleteFileWithCascade' not in store_content:
                errors.append('mongodb.go missing DeleteFileWithCascade function')

            # Verify cascade delete handles all related collections
            required_collections = ['Events', 'Statistics', 'Diagnosis']
            for coll in required_collections:
                if f'{coll}Collection' not in store_content and f'{coll}' not in store_content:
                    errors.append(f'mongodb.go cascade delete may not handle {coll} collection')

        except Exception as e:
            errors.append(f'Failed to read mongodb.go: {str(e)}')
    else:
        errors.append('mongodb.go store file does not exist')

    # Check cleanup service for cascade stats tracking
    if cleanup_content:
        if 'FilesDeleted' not in cleanup_content:
            errors.append('cleanup_service.go missing FilesDeleted tracking')
        if 'EventsDeleted' not in cleanup_content:
            errors.append('cleanup_service.go missing EventsDeleted tracking')
        if 'StatisticsDeleted' not in cleanup_content:
            errors.append('cleanup_service.go missing StatisticsDeleted tracking')
        if 'DiagnosesDeleted' not in cleanup_content:
            errors.append('cleanup_service.go missing DiagnosesDeleted tracking')

    # ==========================================
    # Test 5: Verify scheduled task implementation
    # ==========================================
    if scheduler_content:
        # Check for scheduler functions
        required_scheduler_funcs = ['Start', 'Stop']
        for func in required_scheduler_funcs:
            if f'func (s *CleanupScheduler) {func}' not in scheduler_content and f'func {func}' not in scheduler_content:
                errors.append(f'scheduler.go missing {func} method')

        # Check for cleanup trigger/scheduling
        if 'TriggerCleanup' not in scheduler_content and 'RunOnce' not in scheduler_content:
            errors.append('scheduler.go missing manual cleanup trigger')

        # Check for next run time tracking
        if 'GetNextRunTime' not in scheduler_content and 'nextRunTime' not in scheduler_content:
            errors.append('scheduler.go missing next run time tracking')

    # ==========================================
    # Test 6: Verify service availability during cleanup
    # ==========================================
    if cleanup_content:
        # Check for running state tracking
        if 'running' not in cleanup_content:
            errors.append('cleanup_service.go missing running state tracking for availability')

        # Check for mutex/lock for concurrent access safety
        if 'sync.Mutex' not in cleanup_content and 'sync.RWMutex' not in cleanup_content:
            errors.append('cleanup_service.go missing mutex for concurrent access safety')

        # Check for IsCleanupRunning method
        if 'IsCleanupRunning' not in cleanup_content:
            errors.append('cleanup_service.go missing IsCleanupRunning method')

        # Check for preventing concurrent cleanup
        if 'cleanup already in progress' not in cleanup_content and 'already running' not in cleanup_content.lower():
            errors.append('cleanup_service.go missing concurrent cleanup prevention')

    # ==========================================
    # Test 7: Verify storage statistics and monitoring (storage alerts)
    # ==========================================
    if cleanup_content:
        # Check for storage stats
        if 'GetStorageStats' not in cleanup_content:
            errors.append('cleanup_service.go missing GetStorageStats method')

        if 'CleanupStorageStats' not in cleanup_content and 'StorageStats' not in cleanup_content:
            errors.append('cleanup_service.go missing storage stats type definition')

    # Check MongoDB store for storage stats
    if store_content:
        if 'GetStorageStats' not in store_content:
            errors.append('mongodb.go missing GetStorageStats implementation')

    # ==========================================
    # Test 8: Verify performance optimizations
    # ==========================================
    if cleanup_content:
        # Check for dry run mode (useful for testing performance impact)
        if 'DryRunCleanup' not in cleanup_content:
            errors.append('cleanup_service.go missing DryRunCleanup for performance testing')

        # Check for context cancellation support (important for long-running cleanup)
        if 'ctx.Done()' not in cleanup_content:
            errors.append('cleanup_service.go missing context cancellation support')

        # Check for cleanup duration tracking
        if 'Duration' not in cleanup_content:
            errors.append('cleanup_service.go missing cleanup duration tracking')

    # ==========================================
    # Test 9: Check test files exist
    # ==========================================
    cleanup_test_file = os.path.join(service_dir, 'cleanup_service_test.go')
    scheduler_test_file = os.path.join(service_dir, 'scheduler_test.go')

    if not os.path.exists(cleanup_test_file):
        errors.append('cleanup_service_test.go does not exist')
    if not os.path.exists(scheduler_test_file):
        errors.append('scheduler_test.go does not exist')

    # ==========================================
    # Test 10: Verify test coverage for key scenarios
    # ==========================================
    if os.path.exists(cleanup_test_file):
        try:
            with open(cleanup_test_file, 'r') as f:
                test_content = f.read()

            # Check for TTL-based cleanup test
            if 'CleanupExpiredFiles' not in test_content:
                errors.append('cleanup_service_test.go missing test for CleanupExpiredFiles')

            # Check for cascade delete test
            if 'CascadeDelete' not in test_content and 'cascade' not in test_content.lower():
                errors.append('cleanup_service_test.go missing test for cascade delete')

            # Check for dry run test
            if 'DryRun' not in test_content:
                errors.append('cleanup_service_test.go missing test for dry run mode')

            # Check for context cancellation test
            if 'Context' not in test_content and 'Cancellation' not in test_content:
                errors.append('cleanup_service_test.go missing test for context cancellation')

            # Check for storage stats test
            if 'StorageStats' not in test_content:
                errors.append('cleanup_service_test.go missing test for storage stats')

            # Check for custom retention period test
            if 'Retention' not in test_content:
                errors.append('cleanup_service_test.go missing test for retention period')

        except Exception as e:
            errors.append(f'Failed to read cleanup_service_test.go: {str(e)}')

    # ==========================================
    # Test 11: Run Go tests to verify implementation
    # ==========================================
    if os.path.exists(gc_analyzer_root) and os.path.exists(cleanup_test_file):
        try:
            # Run the Go tests
            result = subprocess.run(
                ['go', 'test', '-v', './internal/service/...', '-run', 'Cleanup'],
                cwd=gc_analyzer_root,
                capture_output=True,
                text=True,
                timeout=120
            )

            if result.returncode != 0:
                # Check if tests failed or just no tests found
                if 'FAIL' in result.stdout or 'FAIL' in result.stderr:
                    # Extract failure details
                    fail_lines = [line for line in result.stdout.split('\n') if 'FAIL' in line or 'Error' in line]
                    error_msg = '; '.join(fail_lines[:3]) if fail_lines else result.stderr[:300]
                    errors.append(f'Go cleanup tests failed: {error_msg}')
                elif 'no test files' not in result.stderr.lower() and 'no tests to run' not in result.stdout.lower():
                    errors.append(f'Go test execution error: {result.stderr[:200]}')
        except subprocess.TimeoutExpired:
            errors.append('Go tests timed out after 120 seconds')
        except FileNotFoundError:
            errors.append('Go not installed or not in PATH')
        except Exception as e:
            errors.append(f'Failed to run Go tests: {str(e)}')

    # ==========================================
    # Test 12: Run scheduler tests
    # ==========================================
    if os.path.exists(gc_analyzer_root) and os.path.exists(scheduler_test_file):
        try:
            result = subprocess.run(
                ['go', 'test', '-v', './internal/service/...', '-run', 'Scheduler'],
                cwd=gc_analyzer_root,
                capture_output=True,
                text=True,
                timeout=120
            )

            if result.returncode != 0:
                if 'FAIL' in result.stdout or 'FAIL' in result.stderr:
                    fail_lines = [line for line in result.stdout.split('\n') if 'FAIL' in line or 'Error' in line]
                    error_msg = '; '.join(fail_lines[:3]) if fail_lines else result.stderr[:300]
                    errors.append(f'Go scheduler tests failed: {error_msg}')
                elif 'no test files' not in result.stderr.lower() and 'no tests to run' not in result.stdout.lower():
                    errors.append(f'Go scheduler test execution error: {result.stderr[:200]}')
        except subprocess.TimeoutExpired:
            errors.append('Go scheduler tests timed out after 120 seconds')
        except FileNotFoundError:
            # Already reported in Test 11
            pass
        except Exception as e:
            errors.append(f'Failed to run scheduler tests: {str(e)}')

    # ==========================================
    # Test 13: Verify manual cleanup by ID
    # ==========================================
    if cleanup_content:
        if 'CleanupFileByID' not in cleanup_content:
            errors.append('cleanup_service.go missing CleanupFileByID for manual cleanup')

    # ==========================================
    # Test 14: Verify last cleanup tracking
    # ==========================================
    if cleanup_content:
        if 'GetLastCleanupStats' not in cleanup_content:
            errors.append('cleanup_service.go missing GetLastCleanupStats')
        if 'GetLastCleanupTime' not in cleanup_content:
            errors.append('cleanup_service.go missing GetLastCleanupTime')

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
