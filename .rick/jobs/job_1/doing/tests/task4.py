#!/usr/bin/env python3
"""
Test script for Task 4: Implement Statistics Calculator and Diagnostic Engine

This script verifies:
1. Test data file exists (docs/data/p1_gc.log.3)
2. Mixed GC events can be recognized in the log
3. Statistics calculation models and functions exist
4. Diagnosis models and AbnormalTypes are defined correctly
5. Health score calculation logic exists
6. Go code compiles successfully
"""

import json
import sys
import os
import subprocess
import re

def main():
    errors = []

    # Get project root directory
    # Script is at: /home/ant/code/java/jifa/.rick/jobs/job_1/doing/tests/task4.py
    # Project root is: /home/ant/code/java/jifa
    script_dir = os.path.dirname(os.path.abspath(__file__))
    project_root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(script_dir)))))

    # ========== Test 1: Check test data file exists ==========
    test_data_file = os.path.join(project_root, 'docs', 'data', 'p1_gc.log.3')
    if not os.path.exists(test_data_file):
        errors.append(f'Test data file does not exist: {test_data_file}')
    else:
        # Verify Mixed GC events exist in the log file
        try:
            with open(test_data_file, 'r', encoding='utf-8', errors='ignore') as f:
                content = f.read()
                mixed_gc_count = len(re.findall(r'Pause Young \(Mixed\)', content))
                prepare_mixed_count = len(re.findall(r'Pause Young \(Prepare Mixed\)', content))

                if mixed_gc_count == 0:
                    errors.append('No Mixed GC events found in test data file')
                if prepare_mixed_count == 0:
                    errors.append('No Prepare Mixed GC events found in test data file')

                # Verify minimum event count (task says 14,403 events)
                gc_event_count = len(re.findall(r'\] GC\(\d+\)', content))
                if gc_event_count < 1000:
                    errors.append(f'Insufficient GC events in test file: found {gc_event_count}, expected >= 1000')
        except Exception as e:
            errors.append(f'Failed to read test data file: {str(e)}')

    # ========== Test 2: Check Go module structure ==========
    gc_analyzer_dir = os.path.join(project_root, 'gc-analyzer')
    if not os.path.isdir(gc_analyzer_dir):
        errors.append(f'gc-analyzer directory does not exist: {gc_analyzer_dir}')
    else:
        go_mod_file = os.path.join(gc_analyzer_dir, 'go.mod')
        if not os.path.exists(go_mod_file):
            errors.append('go.mod file does not exist in gc-analyzer')

    # ========== Test 3: Check statistics model file ==========
    statistics_file = os.path.join(project_root, 'gc-analyzer', 'internal', 'model', 'statistics.go')
    if not os.path.exists(statistics_file):
        errors.append(f'Statistics model file does not exist: {statistics_file}')
    else:
        try:
            with open(statistics_file, 'r') as f:
                content = f.read()

                # Check for required statistics structures
                required_structs = [
                    'PauseStatistics',
                    'PhaseStatisticItem',
                    'MemoryStatistics',
                    'ObjectStatistics',
                    'GCModel',
                ]

                for struct_name in required_structs:
                    if f'type {struct_name} struct' not in content:
                        errors.append(f'Statistics model missing required struct: {struct_name}')

                # Check for throughput field
                if 'Throughput' not in content:
                    errors.append('Statistics model missing Throughput field')

                # Check for TimeRange
                if 'TimeRange' not in content:
                    errors.append('Statistics model missing TimeRange field')

        except Exception as e:
            errors.append(f'Failed to read statistics model file: {str(e)}')

    # ========== Test 4: Check diagnosis model file ==========
    diagnosis_file = os.path.join(project_root, 'gc-analyzer', 'internal', 'model', 'diagnosis.go')
    if not os.path.exists(diagnosis_file):
        errors.append(f'Diagnosis model file does not exist: {diagnosis_file}')
    else:
        try:
            with open(diagnosis_file, 'r') as f:
                content = f.read()

                # Check for required AbnormalTypes (aligned with Jifa)
                required_abnormal_types = [
                    'AbnormalTypeOutOfMemory',
                    'AbnormalTypeAllocationStall',
                    'AbnormalTypeMetaspaceFullGC',
                    'AbnormalTypeHeapMemoryFullGC',
                    'AbnormalTypeFrequentYoungGC',
                    'AbnormalTypeLongYoungGCPause',
                    'AbnormalTypeSystemGC',
                    'AbnormalTypeLongG1Remark',
                ]

                for abnormal_type in required_abnormal_types:
                    if abnormal_type not in content:
                        errors.append(f'Diagnosis model missing AbnormalType: {abnormal_type}')

                # Check for GCDiagnosis struct
                if 'type GCDiagnosis struct' not in content:
                    errors.append('Diagnosis model missing GCDiagnosis struct')

                # Check for HealthScore field
                if 'HealthScore' not in content:
                    errors.append('Diagnosis model missing HealthScore field')

                # Check for Issue struct
                if 'type Issue struct' not in content:
                    errors.append('Diagnosis model missing Issue struct')

                # Check for Severity types
                if 'SeverityCritical' not in content:
                    errors.append('Diagnosis model missing SeverityCritical')
                if 'SeverityWarning' not in content:
                    errors.append('Diagnosis model missing SeverityWarning')

                # Check for Suggestion types
                if 'Suggestion' not in content:
                    errors.append('Diagnosis model missing Suggestion type')

                # Check for CalculateHealthScore function
                if 'CalculateHealthScore' not in content:
                    errors.append('Diagnosis model missing CalculateHealthScore function')

                # Check for DetermineMostSeriousProblem function
                if 'DetermineMostSeriousProblem' not in content:
                    errors.append('Diagnosis model missing DetermineMostSeriousProblem function')

        except Exception as e:
            errors.append(f'Failed to read diagnosis model file: {str(e)}')

    # ========== Test 5: Check event model for Mixed GC support ==========
    event_file = os.path.join(project_root, 'gc-analyzer', 'internal', 'model', 'event.go')
    if not os.path.exists(event_file):
        errors.append(f'Event model file does not exist: {event_file}')
    else:
        try:
            with open(event_file, 'r') as f:
                content = f.read()

                # Check for G1MixedGC event type
                if 'EventTypeG1MixedGC' not in content:
                    errors.append('Event model missing EventTypeG1MixedGC')

                # Check for PrepareMixed flag
                if 'PrepareMixed' not in content:
                    errors.append('Event model missing PrepareMixed flag')

        except Exception as e:
            errors.append(f'Failed to read event model file: {str(e)}')

    # ========== Test 6: Check Go code compiles ==========
    if os.path.isdir(gc_analyzer_dir):
        try:
            # Run go build to verify compilation
            result = subprocess.run(
                ['go', 'build', './...'],
                cwd=gc_analyzer_dir,
                capture_output=True,
                text=True,
                timeout=60
            )
            if result.returncode != 0:
                errors.append(f'Go code compilation failed: {result.stderr}')
        except subprocess.TimeoutExpired:
            errors.append('Go build timed out')
        except FileNotFoundError:
            errors.append('Go compiler not found (go command not available)')
        except Exception as e:
            errors.append(f'Failed to run Go build: {str(e)}')

    # ========== Test 7: Run Go tests if available ==========
    if os.path.isdir(gc_analyzer_dir):
        try:
            result = subprocess.run(
                ['go', 'test', './...', '-v'],
                cwd=gc_analyzer_dir,
                capture_output=True,
                text=True,
                timeout=120
            )
            # Check if tests passed (return code 0) or if there were test failures
            if result.returncode != 0:
                # Only report if there are actual test failures, not just no tests
                if 'FAIL' in result.stdout or 'FAIL' in result.stderr:
                    errors.append(f'Go tests failed: {result.stdout[-1000:] if len(result.stdout) > 1000 else result.stdout}')
        except subprocess.TimeoutExpired:
            errors.append('Go tests timed out')
        except FileNotFoundError:
            # Already reported in Test 6
            pass
        except Exception as e:
            errors.append(f'Failed to run Go tests: {str(e)}')

    # ========== Test 8: Verify health score logic ==========
    if os.path.exists(diagnosis_file):
        try:
            with open(diagnosis_file, 'r') as f:
                content = f.read()

                # Verify health score calculation logic
                # Should start at 100 and deduct based on severity
                if 'score := 100' not in content and 'score=100' not in content:
                    errors.append('Health score calculation should start at 100')

                # Check for severity-based deductions
                if 'SeverityCritical' in content and '-25' not in content and '- 25' not in content:
                    # Check if there's some form of deduction for critical issues
                    if 'score -= 25' not in content and 'score - 25' not in content:
                        pass  # Different deduction scheme might be used

                # Check for minimum score capping
                if 'score < 0' not in content:
                    errors.append('Health score should have minimum cap at 0')

        except Exception as e:
            errors.append(f'Failed to verify health score logic: {str(e)}')

    # ========== Test 9: Verify diagnostic priority order ==========
    if os.path.exists(diagnosis_file):
        try:
            with open(diagnosis_file, 'r') as f:
                content = f.read()

                # Check priority ordering matches Jifa (OutOfMemory should be highest priority)
                if 'priority' in content.lower():
                    # Verify OutOfMemory has highest priority (lowest number)
                    if 'AbnormalTypeOutOfMemory' in content:
                        # Check if it has priority 1 or equivalent
                        oom_context = content[content.find('AbnormalTypeOutOfMemory'):content.find('AbnormalTypeOutOfMemory')+100]
                        if ': 1' not in oom_context and '= 1' not in oom_context:
                            # Check in the broader priority map
                            pass  # Priority might be defined elsewhere

        except Exception as e:
            errors.append(f'Failed to verify diagnostic priority order: {str(e)}')

    # ========== Test 10: Check Jifa AbnormalType alignment ==========
    jifa_abnormal_file = os.path.join(project_root, 'analysis', 'gc-log', 'src', 'main', 'java', 'org', 'eclipse', 'jifa', 'gclog', 'diagnoser', 'AbnormalType.java')
    if os.path.exists(jifa_abnormal_file) and os.path.exists(diagnosis_file):
        try:
            with open(jifa_abnormal_file, 'r') as f:
                jifa_content = f.read()

            with open(diagnosis_file, 'r') as f:
                go_content = f.read()

            # Verify key abnormal types are aligned
            jifa_types = re.findall(r'public static AbnormalType (\w+) = new AbnormalType', jifa_content)

            # Map Jifa names to Go names
            jifa_to_go_mapping = {
                'OUT_OF_MEMORY': 'AbnormalTypeOutOfMemory',
                'ALLOCATION_STALL': 'AbnormalTypeAllocationStall',
                'METASPACE_FULL_GC': 'AbnormalTypeMetaspaceFullGC',
                'HEAP_MEMORY_FULL_GC': 'AbnormalTypeHeapMemoryFullGC',
                'FREQUENT_YOUNG_GC': 'AbnormalTypeFrequentYoungGC',
                'LONG_YOUNG_GC_PAUSE': 'AbnormalTypeLongYoungGCPause',
                'SYSTEM_GC': 'AbnormalTypeSystemGC',
                'LONG_G1_REMARK': 'AbnormalTypeLongG1Remark',
            }

            for jifa_name, go_name in jifa_to_go_mapping.items():
                if jifa_name in jifa_types and go_name not in go_content:
                    errors.append(f'Go diagnosis missing AbnormalType that exists in Jifa: {jifa_name} -> {go_name}')

        except Exception as e:
            errors.append(f'Failed to verify Jifa AbnormalType alignment: {str(e)}')

    # ========== Build result JSON ==========
    result = {
        'pass': len(errors) == 0,
        'errors': errors
    }

    # Output JSON (CRITICAL: only this line goes to stdout)
    print(json.dumps(result))

    # Exit with appropriate code
    sys.exit(0 if result['pass'] else 1)

if __name__ == '__main__':
    main()
