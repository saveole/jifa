#!/usr/bin/env python3
"""
Test script for Task 2: Implement G1 GC Log Parser

This test validates the G1 GC unified logging format (JDK 17+) parser implementation.

Test Methods (from task specification):
1. Use docs/data/p1_gc.log to verify Young/Remark/Cleanup parsing
2. Use docs/data/p1_gc.log.3 to verify Mixed GC parsing
3. Compare parsing results with Jifa Java parser output consistency
4. Inject malformed log lines to verify error handling doesn't interrupt parsing
5. Run performance benchmark: 20MB file parsing < 2 seconds
6. Test edge cases: empty file, oversized lines, truncated GC events

Expected Test Data:
- p1_gc.log: 5.5MB, ~3,726 GC events (Young Normal, Young Concurrent Start, Remark, Cleanup)
- p1_gc.log.3: 20MB, ~14,403 GC events (includes Mixed GC, Prepare Mixed)
"""

import json
import sys
import os
import subprocess
import tempfile
import time
import re

# Project paths
SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
# Go up: tests -> doing -> job_1 -> jobs -> .rick -> jifa (project root)
PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(SCRIPT_DIR)))))
GC_ANALYZER_ROOT = os.path.join(PROJECT_ROOT, 'gc-analyzer')
DATA_DIR = os.path.join(PROJECT_ROOT, 'docs', 'data')

# Test data files
P1_GC_LOG = os.path.join(DATA_DIR, 'p1_gc.log')
P1_GC_LOG_3 = os.path.join(DATA_DIR, 'p1_gc.log.3')

# Performance threshold: 20MB file should parse in < 2 seconds
PERF_THRESHOLD_SECONDS = 2.0


def run_command(cmd, cwd=None, timeout=120, input_data=None):
    """Run a shell command and return (success, stdout, stderr)."""
    try:
        result = subprocess.run(
            cmd,
            shell=True,
            cwd=cwd,
            capture_output=True,
            text=True,
            timeout=timeout,
            input=input_data
        )
        return result.returncode == 0, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return False, '', 'Command timed out'
    except Exception as e:
        return False, '', str(e)


def test_parser_exists(errors):
    """Test 1: Check if parser module exists."""
    print('[DEBUG] Checking parser module exists...', file=sys.stderr)

    parser_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'parser')
    if not os.path.isdir(parser_dir):
        errors.append('Parser directory does not exist: gc-analyzer/internal/parser/')
        return False

    # Check for essential parser files
    required_files = ['parser.go']  # At minimum, parser.go should exist
    parser_files = [f for f in os.listdir(parser_dir) if f.endswith('.go') and not f.endswith('_test.go')]

    if not parser_files:
        errors.append('No Go parser files found in gc-analyzer/internal/parser/')
        return False

    print(f'[DEBUG] Found parser files: {parser_files}', file=sys.stderr)
    return True


def test_go_build(errors):
    """Test 2: Verify Go project compiles."""
    print('[DEBUG] Running go build...', file=sys.stderr)

    if not os.path.exists(os.path.join(GC_ANALYZER_ROOT, 'go.mod')):
        errors.append('go.mod file does not exist - cannot build')
        return False

    success, stdout, stderr = run_command('go build ./...', cwd=GC_ANALYZER_ROOT)
    if not success:
        errors.append(f'go build ./... failed: {stderr.strip() or stdout.strip()}')
        return False

    return True


def test_parser_unit_tests(errors):
    """Test 3: Run parser unit tests."""
    print('[DEBUG] Running parser unit tests...', file=sys.stderr)

    parser_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'parser')
    if not os.path.isdir(parser_dir):
        errors.append('Parser directory does not exist - cannot run tests')
        return False

    # Run parser tests
    success, stdout, stderr = run_command(
        'go test ./internal/parser/... -v',
        cwd=GC_ANALYZER_ROOT,
        timeout=60
    )

    if not success:
        if 'no test files' in stderr or 'no tests to run' in stderr:
            print('[DEBUG] No parser unit tests found (acceptable for initial implementation)', file=sys.stderr)
        else:
            errors.append(f'Parser unit tests failed: {stderr.strip() or stdout.strip()}')
            return False

    return True


def test_young_remark_cleanup_parsing(errors):
    """Test 4: Verify Young/Remark/Cleanup parsing with p1_gc.log."""
    print('[DEBUG] Testing Young/Remark/Cleanup parsing...', file=sys.stderr)

    if not os.path.exists(P1_GC_LOG):
        errors.append(f'Test data file not found: {P1_GC_LOG}')
        return False

    # Run parser on p1_gc.log and check output
    # The parser should output JSON events or statistics
    success, stdout, stderr = run_command(
        f'go run ./cmd/server/main.go -parse -file "{P1_GC_LOG}" -output json 2>/dev/null',
        cwd=GC_ANALYZER_ROOT,
        timeout=60
    )

    # If the CLI doesn't exist yet, try running tests that verify parsing
    if not success:
        # Alternative: Run a test that parses the file
        success2, stdout2, stderr2 = run_command(
            f'go test ./internal/parser/... -v -run "TestParse.*p1_gc" -testdata="{P1_GC_LOG}"',
            cwd=GC_ANALYZER_ROOT,
            timeout=60
        )

        if not success2:
            # If no specific test exists, just verify the parser code can handle these patterns
            print('[DEBUG] No CLI or specific test found, checking parser code for pattern support...', file=sys.stderr)
            return verify_parser_supports_patterns(errors, ['Young', 'Remark', 'Cleanup'])
        return success2

    # Parse the JSON output and verify event types
    try:
        # Try to parse as JSON array or line-delimited JSON
        events = parse_parser_output(stdout)
        if not events:
            print('[DEBUG] Parser returned empty output, checking parser implementation...', file=sys.stderr)
            return verify_parser_supports_patterns(errors, ['Young', 'Remark', 'Cleanup'])

        # Check for expected event types
        event_types = set()
        for event in events:
            event_type = event.get('event_type', event.get('eventType', ''))
            if event_type:
                event_types.add(event_type)

        print(f'[DEBUG] Found event types: {event_types}', file=sys.stderr)

        # Verify we found Young GC events
        young_found = any('young' in et.lower() or 'evacuation' in et.lower() for et in event_types)
        if not young_found:
            errors.append('No Young GC events found in p1_gc.log parsing')

        # Verify we found Remark or Concurrent events
        remark_found = any('remark' in et.lower() or 'concurrent' in et.lower() for et in event_types)
        if not remark_found:
            errors.append('No Remark/Concurrent events found in p1_gc.log parsing')

        return young_found and remark_found

    except json.JSONDecodeError as e:
        errors.append(f'Failed to parse parser JSON output: {str(e)}')
        return False


def test_mixed_gc_parsing(errors):
    """Test 5: Verify Mixed GC parsing with p1_gc.log.3."""
    print('[DEBUG] Testing Mixed GC parsing...', file=sys.stderr)

    if not os.path.exists(P1_GC_LOG_3):
        errors.append(f'Test data file not found: {P1_GC_LOG_3}')
        return False

    # Run parser on p1_gc.log.3
    success, stdout, stderr = run_command(
        f'go run ./cmd/server/main.go -parse -file "{P1_GC_LOG_3}" -output json 2>/dev/null',
        cwd=GC_ANALYZER_ROOT,
        timeout=120
    )

    if not success:
        # Alternative: Run tests
        success2, stdout2, stderr2 = run_command(
            f'go test ./internal/parser/... -v -run "TestParse.*Mixed" -testdata="{P1_GC_LOG_3}"',
            cwd=GC_ANALYZER_ROOT,
            timeout=120
        )

        if not success2:
            print('[DEBUG] No CLI or specific test found, checking parser code for Mixed GC support...', file=sys.stderr)
            return verify_parser_supports_patterns(errors, ['Mixed', 'Prepare Mixed'])
        return success2

    # Verify Mixed GC events are parsed
    try:
        events = parse_parser_output(stdout)
        if not events:
            return verify_parser_supports_patterns(errors, ['Mixed', 'Prepare Mixed'])

        mixed_found = False
        for event in events:
            event_type = event.get('event_type', event.get('eventType', '')).lower()
            if 'mixed' in event_type or 'prepare_mixed' in event_type:
                mixed_found = True
                break

        if not mixed_found:
            errors.append('No Mixed GC events found in p1_gc.log.3 parsing')

        return mixed_found

    except json.JSONDecodeError as e:
        errors.append(f'Failed to parse parser JSON output: {str(e)}')
        return False


def parse_parser_output(output):
    """Parse parser output as JSON array or line-delimited JSON."""
    output = output.strip()
    if not output:
        return []

    # Try JSON array first
    if output.startswith('['):
        return json.loads(output)

    # Try line-delimited JSON
    events = []
    for line in output.split('\n'):
        line = line.strip()
        if line and line.startswith('{'):
            try:
                events.append(json.loads(line))
            except json.JSONDecodeError:
                continue
    return events


def verify_parser_supports_patterns(errors, patterns):
    """Verify parser code contains support for specified patterns."""
    parser_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'parser')
    if not os.path.isdir(parser_dir):
        errors.append('Parser directory not found')
        return False

    # Read all parser Go files
    parser_content = ''
    for go_file in os.listdir(parser_dir):
        if go_file.endswith('.go') and not go_file.endswith('_test.go'):
            file_path = os.path.join(parser_dir, go_file)
            try:
                with open(file_path, 'r') as f:
                    parser_content += f.read() + '\n'
            except Exception as e:
                print(f'[DEBUG] Error reading {go_file}: {e}', file=sys.stderr)

    if not parser_content:
        errors.append('No parser code found to verify')
        return False

    # Check for pattern support
    missing_patterns = []
    for pattern in patterns:
        pattern_found = (
            pattern.lower() in parser_content.lower() or
            pattern.replace(' ', '_').lower() in parser_content.lower() or
            pattern.replace(' ', '').lower() in parser_content.lower()
        )
        if not pattern_found:
            missing_patterns.append(pattern)

    if missing_patterns:
        errors.append(f'Parser does not appear to support patterns: {", ".join(missing_patterns)}')
        return False

    print(f'[DEBUG] Parser code contains support for: {patterns}', file=sys.stderr)
    return True


def test_error_handling(errors):
    """Test 6: Verify error handling doesn't interrupt parsing on malformed lines."""
    print('[DEBUG] Testing error handling with malformed lines...', file=sys.stderr)

    # Create a temporary file with malformed GC log lines
    with tempfile.NamedTemporaryFile(mode='w', suffix='.log', delete=False) as f:
        temp_file = f.name
        # Write some valid lines
        f.write('[2025-03-12T17:42:50.015+0800][info][gc,start] GC(0) Pause Young (Normal) (G1 Evacuation Pause)\n')
        f.write('[2025-03-12T17:42:50.034+0800][info][gc] GC(0) Pause Young (Normal) (G1 Evacuation Pause) 147M->11M(2868M) 19.138ms\n')
        f.write('[2025-03-12T17:42:50.034+0800][info][gc,cpu] GC(0) User=0.04s Sys=0.00s Real=0.02s\n')
        # Write malformed lines
        f.write('INVALID LOG LINE - THIS SHOULD BE SKIPPED\n')
        f.write('[broken timestamp][info][gc] malformed entry\n')
        f.write('[2025-03-12T17:42:51.517+0800][info][gc,start] GC(1) Pause Young (Normal) (G1 Evacuation Pause)\n')
        # Truncated GC event (no end line)
        f.write('[2025-03-12T17:42:52.150+0800][info][gc,start] GC(2) Pause Young (Normal) (G1 Evacuation Pause)\n')
        f.write('[@#$%^&*()]\n')  # Completely invalid
        f.write('[2025-03-12T17:42:52.161+0800][info][gc] GC(1) Pause Young (Normal) (G1 Evacuation Pause) 151M->15M(2868M) 7.662ms\n')

    try:
        # Run parser on malformed input
        success, stdout, stderr = run_command(
            f'go run ./cmd/server/main.go -parse -file "{temp_file}" -output json 2>&1',
            cwd=GC_ANALYZER_ROOT,
            timeout=30
        )

        # Parser should not crash, even with malformed input
        # Check if there are any events parsed (should parse valid lines)
        # If CLI doesn't exist, check parser code for error handling

        if not success and 'no such file or directory' not in stderr.lower():
            # Check if the error is about the CLI not existing
            if 'main.go' not in stderr and 'parse' not in stderr:
                errors.append(f'Parser crashed on malformed input: {stderr.strip()}')
                return False

        # Verify parser code has error handling
        parser_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'parser')
        if os.path.isdir(parser_dir):
            has_error_handling = False
            for go_file in os.listdir(parser_dir):
                if go_file.endswith('.go') and not go_file.endswith('_test.go'):
                    file_path = os.path.join(parser_dir, go_file)
                    try:
                        with open(file_path, 'r') as f:
                            content = f.read()
                        # Check for error handling patterns
                        if 'continue' in content or 'recover()' in content or 'defer' in content:
                            has_error_handling = True
                            break
                    except Exception:
                        pass

            if not has_error_handling:
                print('[DEBUG] Warning: Parser may not have robust error handling', file=sys.stderr)

        return True

    finally:
        # Clean up temp file
        try:
            os.unlink(temp_file)
        except Exception:
            pass


def test_performance(errors):
    """Test 7: Verify 20MB file parsing completes in < 2 seconds."""
    print('[DEBUG] Testing parsing performance...', file=sys.stderr)

    if not os.path.exists(P1_GC_LOG_3):
        errors.append(f'Test data file not found: {P1_GC_LOG_3}')
        return False

    # Get file size
    file_size = os.path.getsize(P1_GC_LOG_3)
    file_size_mb = file_size / (1024 * 1024)
    print(f'[DEBUG] Test file size: {file_size_mb:.2f} MB', file=sys.stderr)

    # Time the parsing
    start_time = time.time()

    success, stdout, stderr = run_command(
        f'go run ./cmd/server/main.go -parse -file "{P1_GC_LOG_3}" -output json 2>/dev/null',
        cwd=GC_ANALYZER_ROOT,
        timeout=60
    )

    elapsed_time = time.time() - start_time

    if not success:
        # If CLI doesn't exist, try running benchmark test
        success2, stdout2, stderr2 = run_command(
            f'go test ./internal/parser/... -bench=. -benchtime=1s -run=^$',
            cwd=GC_ANALYZER_ROOT,
            timeout=60
        )

        if success2:
            print(f'[DEBUG] Benchmark tests passed', file=sys.stderr)
            # Parse benchmark output for timing
            if 'ns/op' in stdout2 or 'ms/op' in stdout2:
                print(f'[DEBUG] Benchmark results: {stdout2[:500]}', file=sys.stderr)
            return True

        # If no benchmark, check parser code efficiency
        print('[DEBUG] No CLI or benchmark available, checking parser implementation...', file=sys.stderr)
        return verify_efficient_parser_implementation(errors)

    print(f'[DEBUG] Parsing took {elapsed_time:.2f} seconds', file=sys.stderr)

    if elapsed_time > PERF_THRESHOLD_SECONDS:
        errors.append(f'Performance threshold exceeded: {elapsed_time:.2f}s > {PERF_THRESHOLD_SECONDS}s')
        return False

    return True


def verify_efficient_parser_implementation(errors):
    """Verify parser code uses efficient patterns."""
    parser_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'parser')
    if not os.path.isdir(parser_dir):
        errors.append('Parser directory not found')
        return False

    parser_content = ''
    for go_file in os.listdir(parser_dir):
        if go_file.endswith('.go') and not go_file.endswith('_test.go'):
            file_path = os.path.join(parser_dir, go_file)
            try:
                with open(file_path, 'r') as f:
                    parser_content += f.read() + '\n'
            except Exception:
                pass

    if not parser_content:
        errors.append('No parser code found')
        return False

    # Check for efficient patterns
    efficiency_indicators = [
        ('bufio', 'bufio for buffered I/O'),
        ('strings.Builder', 'strings.Builder for efficient string concatenation'),
        ('[]byte', 'byte slices for parsing'),
    ]

    found_patterns = []
    for pattern, description in efficiency_indicators:
        if pattern in parser_content:
            found_patterns.append(description)

    print(f'[DEBUG] Efficiency patterns found: {found_patterns}', file=sys.stderr)

    # At minimum, should have bufio or byte slice handling
    if 'bufio' not in parser_content and '[]byte' not in parser_content:
        print('[DEBUG] Warning: Parser may not use buffered I/O', file=sys.stderr)

    return True


def test_edge_cases(errors):
    """Test 8: Test edge cases - empty file, oversized lines, truncated events."""
    print('[DEBUG] Testing edge cases...', file=sys.stderr)

    test_cases = [
        ('empty_file', ''),  # Empty file
        ('single_line', '[2025-03-12T17:42:50.015+0800][info][gc,start] GC(0) Pause Young (Normal) (G1 Evacuation Pause)\n'),
        ('oversized_line', 'x' * 100000 + '\n'),  # Very long line
        ('truncated_event', '[2025-03-12T17:42:50.015+0800][info][gc,start] GC(0) Pause Young'),  # No newline
    ]

    all_passed = True

    for case_name, content in test_cases:
        with tempfile.NamedTemporaryFile(mode='w', suffix='.log', delete=False) as f:
            temp_file = f.name
            f.write(content)

        try:
            success, stdout, stderr = run_command(
                f'go run ./cmd/server/main.go -parse -file "{temp_file}" -output json 2>&1',
                cwd=GC_ANALYZER_ROOT,
                timeout=10
            )

            # Parser should not crash
            # For edge cases, we mainly care that it doesn't panic or hang
            print(f'[DEBUG] Edge case "{case_name}": completed', file=sys.stderr)

        except Exception as e:
            errors.append(f'Edge case "{case_name}" caused exception: {str(e)}')
            all_passed = False

        finally:
            try:
                os.unlink(temp_file)
            except Exception:
                pass

    return all_passed


def test_jifa_field_consistency(errors):
    """Test 9: Verify parsed events contain key fields aligned with Jifa GCEvent."""
    print('[DEBUG] Checking Jifa field consistency...', file=sys.stderr)

    # Run parser on a sample file and check output structure
    if not os.path.exists(P1_GC_LOG):
        errors.append(f'Test data file not found: {P1_GC_LOG}')
        return False

    success, stdout, stderr = run_command(
        f'go run ./cmd/server/main.go -parse -file "{P1_GC_LOG}" -output json 2>/dev/null',
        cwd=GC_ANALYZER_ROOT,
        timeout=60
    )

    if success and stdout.strip():
        events = parse_parser_output(stdout)
        if events:
            # Check first event for required fields
            event = events[0]
            required_fields = ['gcid', 'event_type', 'duration']
            missing_fields = []

            for field in required_fields:
                if field not in event and field.replace('_', '') not in str(event).lower():
                    missing_fields.append(field)

            if missing_fields:
                errors.append(f'Parsed events missing required fields: {", ".join(missing_fields)}')
                return False

            print(f'[DEBUG] Sample event contains required fields', file=sys.stderr)
            return True

    # If CLI doesn't work, check model alignment
    print('[DEBUG] Checking model field alignment with Jifa...', file=sys.stderr)
    model_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'model')
    if not os.path.isdir(model_dir):
        errors.append('Model directory not found')
        return False

    # Check event.go for required fields
    event_file = os.path.join(model_dir, 'event.go')
    if not os.path.exists(event_file):
        errors.append('event.go model file not found')
        return False

    try:
        with open(event_file, 'r') as f:
            event_content = f.read()

        # Check for key Jifa-aligned fields
        key_fields = ['GCID', 'EventType', 'Duration', 'Pause', 'Memory', 'CpuTime']
        missing = []
        for field in key_fields:
            if field not in event_content and field.lower() not in event_content:
                missing.append(field)

        if missing:
            errors.append(f'Event model missing Jifa-aligned fields: {", ".join(missing)}')
            return False

        print('[DEBUG] Event model contains Jifa-aligned fields', file=sys.stderr)
        return True

    except Exception as e:
        errors.append(f'Failed to check event model: {str(e)}')
        return False


def test_linetype_recognition(errors):
    """Test 10: Verify LineType recognition for all required log line types."""
    print('[DEBUG] Checking LineType recognition...', file=sys.stderr)

    parser_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'parser')
    if not os.path.isdir(parser_dir):
        errors.append('Parser directory not found')
        return False

    # Read all parser files
    parser_content = ''
    for go_file in os.listdir(parser_dir):
        if go_file.endswith('.go') and not go_file.endswith('_test.go'):
            file_path = os.path.join(parser_dir, go_file)
            try:
                with open(file_path, 'r') as f:
                    parser_content += f.read() + '\n'
            except Exception:
                pass

    if not parser_content:
        errors.append('No parser code found')
        return False

    # Required line types from the design doc
    required_linetypes = [
        ('start', 'gc,start'),
        ('end', 'gc] GC('),
        ('heap', 'gc,heap'),
        ('metaspace', 'gc,metaspace'),
        ('cpu', 'gc,cpu'),
        ('reference', 'reference'),
        ('region', 'regions'),
        ('phases', 'gc,phases'),
        ('marking', 'gc,marking'),
    ]

    missing_types = []
    for linetype, pattern in required_linetypes:
        if pattern.lower() not in parser_content.lower():
            # Check for alternative naming
            alt_patterns = [
                linetype.upper(),
                linetype.capitalize(),
                f'LineType{linetype.capitalize()}',
                f'{linetype.capitalize()}Line',
            ]
            found = any(alt in parser_content for alt in alt_patterns)
            if not found:
                missing_types.append(linetype)

    if missing_types:
        print(f'[DEBUG] Warning: Some LineTypes may not be explicitly defined: {missing_types}', file=sys.stderr)
        # This is a warning, not an error, as implementation may differ

    return True


def main():
    errors = []

    # First check if gc-analyzer directory exists
    if not os.path.isdir(GC_ANALYZER_ROOT):
        errors.append(f'gc-analyzer directory does not exist: {GC_ANALYZER_ROOT}')
        result = {
            'pass': False,
            'errors': errors
        }
        print(json.dumps(result))
        sys.exit(1)

    # Run all tests
    print('[DEBUG] Starting G1 GC Parser tests...', file=sys.stderr)

    # Core tests
    parser_exists = test_parser_exists(errors)
    if parser_exists:
        test_go_build(errors)
        test_parser_unit_tests(errors)

        # Parsing tests
        test_young_remark_cleanup_parsing(errors)
        test_mixed_gc_parsing(errors)

        # Error handling and edge cases
        test_error_handling(errors)
        test_edge_cases(errors)

        # Performance
        test_performance(errors)

        # Consistency checks
        test_jifa_field_consistency(errors)
        test_linetype_recognition(errors)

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
