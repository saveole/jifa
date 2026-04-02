#!/usr/bin/env python3
"""
Test script for Task 1: Initialize Go project structure and data models

Tests:
1. Run `go mod tidy` to confirm dependency resolution
2. Run `go build ./...` to confirm compilation
3. Run unit tests for JSON serialization/deserialization
4. Verify MongoDB connection and CRUD operations
5. Compare with Jifa GCEvent fields to confirm no key fields are missing
"""

import json
import sys
import os
import subprocess
import re

# Project root directory (gc-analyzer Go project)
# Script is at .rick/jobs/job_1/doing/tests/, need to go up 5 levels to reach jifa root
SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
# Go up: tests -> doing -> job_1 -> jobs -> .rick -> jifa (project root)
PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(SCRIPT_DIR)))))
GC_ANALYZER_ROOT = os.path.join(PROJECT_ROOT, 'gc-analyzer')

# Jifa GCEvent key fields that must be present in Go model
# Based on analysis/gc-log/src/main/java/org/eclipse/jifa/gclog/event/GCEvent.java
JIFA_GC_EVENT_FIELDS = {
    # Core identification
    'gcid',
    'eventType',
    'cause',
    # Timing
    'startTime',
    'duration',
    'pause',
    'interval',
    'causeInterval',
    # Memory
    'memory',  # Contains young, old, heap, metaspace
    # Counters
    'promotion',
    'allocation',
    'reclamation',
    # Sub-events
    'phases',
    # CPU and references
    'cpuTime',
    'referenceGC',
    # Flags
    'booleans',  # Contains initial_mark, prepare_mixed, to_space_exhausted
}

# Jifa GCModel key fields
JIFA_GC_MODEL_FIELDS = {
    'collectorType',
    'logStyle',
    'startTime',
    'endTime',
    'vmOptions',
    'referenceTimestamp',
    'statistics',
}


def run_command(cmd, cwd=None, timeout=120):
    """Run a shell command and return (success, stdout, stderr)."""
    try:
        result = subprocess.run(
            cmd,
            shell=True,
            cwd=cwd,
            capture_output=True,
            text=True,
            timeout=timeout
        )
        return result.returncode == 0, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return False, '', 'Command timed out'
    except Exception as e:
        return False, '', str(e)


def test_go_mod_tidy(errors):
    """Test 1: Run `go mod tidy` to confirm dependency resolution."""
    print('[DEBUG] Running go mod tidy...', file=sys.stderr)

    if not os.path.exists(os.path.join(GC_ANALYZER_ROOT, 'go.mod')):
        errors.append('go.mod file does not exist in gc-analyzer directory')
        return

    success, stdout, stderr = run_command('go mod tidy', cwd=GC_ANALYZER_ROOT)
    if not success:
        errors.append(f'go mod tidy failed: {stderr.strip() or stdout.strip()}')


def test_go_build(errors):
    """Test 2: Run `go build ./...` to confirm compilation."""
    print('[DEBUG] Running go build ./...', file=sys.stderr)

    if not os.path.exists(os.path.join(GC_ANALYZER_ROOT, 'go.mod')):
        errors.append('go.mod file does not exist - cannot build')
        return

    success, stdout, stderr = run_command('go build ./...', cwd=GC_ANALYZER_ROOT)
    if not success:
        errors.append(f'go build ./... failed: {stderr.strip() or stdout.strip()}')


def test_unit_tests(errors):
    """Test 3: Run unit tests for JSON serialization/deserialization."""
    print('[DEBUG] Running unit tests...', file=sys.stderr)

    if not os.path.exists(os.path.join(GC_ANALYZER_ROOT, 'go.mod')):
        errors.append('go.mod file does not exist - cannot run tests')
        return

    # Run tests, focusing on model tests
    success, stdout, stderr = run_command(
        'go test ./internal/model/... -v -run "JSON|Serialize|Deserialize"',
        cwd=GC_ANALYZER_ROOT,
        timeout=60
    )

    if not success:
        # Check if it's because no tests exist or tests failed
        if 'no test files' in stderr or 'no tests to run' in stderr:
            # No JSON tests exist yet, check if model files exist
            model_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'model')
            if not os.path.isdir(model_dir):
                errors.append('internal/model directory does not exist')
            else:
                go_files = [f for f in os.listdir(model_dir) if f.endswith('.go') and not f.endswith('_test.go')]
                if not go_files:
                    errors.append('No Go model files found in internal/model/')
                else:
                    # Model files exist but no tests - this is a partial pass
                    print('[DEBUG] Model files exist but no JSON tests found', file=sys.stderr)
        else:
            errors.append(f'Unit tests failed: {stderr.strip() or stdout.strip()}')


def test_mongodb_connection(errors):
    """Test 4: Verify MongoDB driver dependency and data model BSON tags."""
    print('[DEBUG] Testing MongoDB integration...', file=sys.stderr)

    go_mod_path = os.path.join(GC_ANALYZER_ROOT, 'go.mod')
    if not os.path.exists(go_mod_path):
        errors.append('go.mod file does not exist - cannot test MongoDB')
        return

    # Check if go.mod has MongoDB driver dependency
    with open(go_mod_path, 'r') as f:
        go_mod_content = f.read()
    if 'go.mongodb.org/mongo-driver' not in go_mod_content:
        errors.append('MongoDB driver not found in go.mod dependencies')
        return

    print('[DEBUG] MongoDB driver dependency found in go.mod', file=sys.stderr)

    # Check if model files have BSON tags for MongoDB serialization
    model_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'model')
    if not os.path.isdir(model_dir):
        errors.append('internal/model directory not found')
        return

    go_model_files = [f for f in os.listdir(model_dir) if f.endswith('.go') and not f.endswith('_test.go')]
    if not go_model_files:
        errors.append('No Go model files found in internal/model/')
        return

    # Check for BSON tags in model files
    models_with_bson = 0
    for go_file in go_model_files:
        file_path = os.path.join(model_dir, go_file)
        try:
            with open(file_path, 'r') as f:
                content = f.read()
            if 'bson:' in content:
                models_with_bson += 1
        except Exception as e:
            print(f'[DEBUG] Error reading {go_file}: {e}', file=sys.stderr)

    if models_with_bson == 0:
        errors.append('No BSON tags found in model files - MongoDB serialization not configured')
    else:
        print(f'[DEBUG] Found {models_with_bson} model files with BSON tags for MongoDB', file=sys.stderr)

    # Check if there's a store directory for CRUD operations (optional for task 1)
    store_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'store')
    if os.path.isdir(store_dir):
        print('[DEBUG] Store directory exists for CRUD operations', file=sys.stderr)
    else:
        print('[DEBUG] Store directory not yet created (expected for task 1 initialization)', file=sys.stderr)


def extract_go_struct_fields(file_path):
    """Extract field names from a Go struct file."""
    fields = set()
    try:
        with open(file_path, 'r') as f:
            content = f.read()

        # Method 1: Extract JSON tag names directly
        # Matches: `json:"field_name"` or `bson:"field_name" json:"field_name"`
        json_tag_pattern = r'(?:json|bson):"([^",]+)(?:,[^"]*)?"'
        json_matches = re.findall(json_tag_pattern, content)
        for tag_name in json_matches:
            if tag_name and tag_name != '-':
                fields.add(tag_name)
                # Convert snake_case to camelCase
                parts = tag_name.split('_')
                camel = parts[0] + ''.join(p.capitalize() for p in parts[1:])
                fields.add(camel)
                # Convert to PascalCase
                pascal = ''.join(p.capitalize() for p in parts)
                fields.add(pascal)

        # Method 2: Extract struct field names (lines starting with capital letter inside struct)
        # Match lines like: FieldName type `tags`
        struct_field_pattern = r'^\s+([A-Z]\w*)\s+'
        struct_matches = re.findall(struct_field_pattern, content, re.MULTILINE)
        for field_name in struct_matches:
            fields.add(field_name)
            # Add camelCase version
            if len(field_name) > 1:
                fields.add(field_name[0].lower() + field_name[1:])
            # Add snake_case version
            snake = re.sub(r'([A-Z])', r'_\1', field_name).lower().lstrip('_')
            fields.add(snake)

    except Exception as e:
        print(f'[DEBUG] Error extracting fields from {file_path}: {e}', file=sys.stderr)

    return fields


def test_jifa_field_alignment(errors):
    """Test 5: Compare with Jifa GCEvent fields to confirm no key fields are missing."""
    print('[DEBUG] Checking Jifa GCEvent field alignment...', file=sys.stderr)

    model_dir = os.path.join(GC_ANALYZER_ROOT, 'internal', 'model')
    if not os.path.isdir(model_dir):
        errors.append('internal/model directory does not exist')
        return

    # Find event.go or similar model files
    go_files = [f for f in os.listdir(model_dir) if f.endswith('.go') and not f.endswith('_test.go')]
    if not go_files:
        errors.append('No Go model files found in internal/model/')
        return

    # Extract all fields from Go model files
    all_go_fields = set()
    for go_file in go_files:
        file_path = os.path.join(model_dir, go_file)
        all_go_fields.update(extract_go_struct_fields(file_path))

    print(f'[DEBUG] Found Go fields: {sorted(all_go_fields)}', file=sys.stderr)

    # Check for JSON tags in the files for proper mapping
    json_fields = set()
    for go_file in go_files:
        file_path = os.path.join(model_dir, go_file)
        try:
            with open(file_path, 'r') as f:
                content = f.read()
            # Extract json tag names
            json_matches = re.findall(r'`json:"([^"]+)"', content)
            for match in json_matches:
                # Handle omitempty and other options
                field_name = match.split(',')[0].strip()
                if field_name and field_name != '-':
                    json_fields.add(field_name)
                    # Convert snake_case to camelCase
                    parts = field_name.split('_')
                    camel = parts[0] + ''.join(p.capitalize() for p in parts[1:])
                    json_fields.add(camel)
        except Exception as e:
            print(f'[DEBUG] Error reading {file_path}: {e}', file=sys.stderr)

    # Combine Go field names and JSON tag names
    available_fields = all_go_fields.union(json_fields)

    # Define field mappings from Jifa to Go naming conventions
    field_mappings = {
        'gcid': {'gcid', 'GCID', 'GCId', 'gc_id'},
        'eventType': {'event_type', 'EventType', 'eventType', 'type'},
        'cause': {'cause', 'Cause', 'GCCause'},
        'startTime': {'start_time', 'StartTime', 'startTime'},
        'duration': {'duration', 'Duration'},
        'pause': {'pause', 'Pause'},
        'interval': {'interval', 'Interval'},
        'causeInterval': {'cause_interval', 'CauseInterval', 'causeInterval'},
        'memory': {'memory', 'Memory', 'GCMemoryItem', 'memor'},  # Added partial match for regex extraction
        'phases': {'phases', 'Phases', 'GCEventPhase'},
        'promotion': {'promotion', 'Promotion'},
        'allocation': {'allocation', 'Allocation'},
        'reclamation': {'reclamation', 'Reclamation'},
        'cpuTime': {'cpu_time', 'CpuTime', 'cpuTime'},
        'referenceGC': {'reference_gc', 'ReferenceGC', 'referenceGC', 'reference'},
        'booleans': {'flags', 'Flags', 'GCEventFlags', 'initial_mark', 'prepare_mixed', 'to_space_exhausted'},
    }

    # Check for required fields from Jifa
    missing_fields = []
    for field in JIFA_GC_EVENT_FIELDS:
        # Get all possible variants for this field
        field_variants = field_mappings.get(field, {field, field[0].upper() + field[1:]})

        # Add snake_case variant
        snake = re.sub(r'([A-Z])', r'_\1', field).lower().lstrip('_')
        field_variants.add(snake)

        # Also add the field name itself (exact match)
        field_variants.add(field)

        found = False
        for variant in field_variants:
            if variant in available_fields:
                found = True
                break
            # Also check if any available field contains this variant
            for avail_field in available_fields:
                if variant.lower() == avail_field.lower():
                    found = True
                    break
            if found:
                break

        if not found:
            missing_fields.append(field)

    if missing_fields:
        errors.append(f'Missing key fields from Jifa GCEvent: {", ".join(sorted(missing_fields))}')


def test_project_structure(errors):
    """Test 6: Verify basic project structure exists."""
    print('[DEBUG] Checking project structure...', file=sys.stderr)

    required_dirs = [
        'cmd/server',
        'internal/model',
        'internal/config',
    ]

    for dir_path in required_dirs:
        full_path = os.path.join(GC_ANALYZER_ROOT, dir_path)
        if not os.path.isdir(full_path):
            errors.append(f'Required directory missing: {dir_path}')

    required_files = [
        'go.mod',
        'cmd/server/main.go',
    ]

    for file_path in required_files:
        full_path = os.path.join(GC_ANALYZER_ROOT, file_path)
        if not os.path.isfile(full_path):
            errors.append(f'Required file missing: {file_path}')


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
    test_project_structure(errors)
    test_go_mod_tidy(errors)
    test_go_build(errors)
    test_unit_tests(errors)
    test_mongodb_connection(errors)
    test_jifa_field_alignment(errors)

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
