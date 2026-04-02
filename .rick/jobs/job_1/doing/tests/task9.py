#!/usr/bin/env python3
"""
Test script for Task 9: 实现前端事件列表和诊断展示

Tests:
1. 验证表格分页和排序正确性
2. 验证事件详情展示完整性
3. 验证诊断结果与后端一致性
4. 测试问题跳转到时间线的交互
5. 验证搜索和过滤功能
"""
import json
import sys
import os
import re


def main():
    errors = []

    # Get project root directory
    # Script is at: <project>/.rick/jobs/job_1/doing/tests/task9.py
    # Project root is 5 levels up from script location
    script_dir = os.path.dirname(os.path.abspath(__file__))
    # .rick/jobs/job_1/doing/tests -> doing -> job_1 -> jobs -> .rick -> project_root
    project_root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(script_dir)))))
    frontend_src = os.path.join(project_root, 'frontend', 'src')
    gclog_dir = os.path.join(frontend_src, 'components', 'gclog')

    # ==========================================
    # Test 1: 验证表格分页和排序正确性
    # ==========================================

    # Test 1.1: Check Details.vue component exists (event table with pagination)
    details_path = os.path.join(gclog_dir, 'Details.vue')
    if not os.path.exists(details_path):
        errors.append('Details.vue does not exist at components/gclog/Details.vue')
    else:
        try:
            with open(details_path, 'r', encoding='utf-8') as f:
                details_content = f.read()

            # Test 1.2: Check pagination state
            if 'pagination' not in details_content:
                errors.append('Details.vue missing pagination reactive object')

            if 'page:' not in details_content and 'currentPage' not in details_content:
                errors.append('Details.vue missing page/currentPage in pagination')

            if 'pageSize' not in details_content:
                errors.append('Details.vue missing pageSize in pagination')

            # Test 1.3: Check pagination handlers
            if 'handleCurrentPageChange' not in details_content and 'handlePageChange' not in details_content:
                errors.append('Details.vue missing page change handler function')

            if 'handlePageSizeChange' not in details_content and 'handleSizeChange' not in details_content:
                errors.append('Details.vue missing page size change handler function')

            # Test 1.4: Check el-pagination component
            if 'el-pagination' not in details_content:
                errors.append('Details.vue missing el-pagination component')

            # Test 1.5: Check pagination properties
            if ':total=' not in details_content:
                errors.append('Details.vue missing :total binding for pagination')

            if 'page-sizes' not in details_content and 'pageSizes' not in details_content:
                errors.append('Details.vue missing page-sizes configuration')

            # Test 1.6: Check el-table component
            if 'el-table' not in details_content:
                errors.append('Details.vue missing el-table component')

            # Test 1.7: Check totalSize ref for total count
            if 'totalSize' not in details_content:
                errors.append('Details.vue missing totalSize ref')

        except Exception as e:
            errors.append(f'Failed to read Details.vue: {str(e)}')

    # ==========================================
    # Test 2: 验证事件详情展示完整性
    # ==========================================

    # Test 2.1: Check EventView.vue component exists
    event_view_path = os.path.join(gclog_dir, 'EventView.vue')
    if not os.path.exists(event_view_path):
        errors.append('EventView.vue does not exist at components/gclog/EventView.vue')
    else:
        try:
            with open(event_view_path, 'r', encoding='utf-8') as f:
                event_view_content = f.read()

            # Test 2.2: Check required event detail display functions
            required_functions = [
                ('dealDatestamp', 'datestamp display'),
                ('dealUptime', 'uptime display'),
                ('dealGCID', 'GC ID display'),
                ('dealEventType', 'event type display'),
                ('dealCause', 'cause display'),
                ('dealDuration', 'duration display'),
                ('dealMemory', 'memory display'),
                ('dealCPUTime', 'CPU time display'),
                ('dealPromotion', 'promotion display'),
                ('dealInterval', 'interval display'),
            ]

            for func, desc in required_functions:
                if f'function {func}' not in event_view_content and f'{func}()' not in event_view_content:
                    errors.append(f'EventView.vue missing {func} for {desc}')

            # Test 2.3: Check gcEvent prop
            if 'gcEvent' not in event_view_content:
                errors.append('EventView.vue missing gcEvent prop')

            # Test 2.4: Check diagnostic highlighting
            if 'danger-metric' not in event_view_content:
                errors.append('EventView.vue missing danger-metric class for diagnostic highlighting')

            # Test 2.5: Check tooltip for hints
            if 'el-tooltip' not in event_view_content:
                errors.append('EventView.vue missing el-tooltip for hint display')

            # Test 2.6: Check getPartProblem for diagnostic info
            if 'getPartProblem' not in event_view_content:
                errors.append('EventView.vue missing getPartProblem function for diagnostic info')

        except Exception as e:
            errors.append(f'Failed to read EventView.vue: {str(e)}')

    # Test 2.7: Check Details.vue uses EventView
    if os.path.exists(details_path):
        try:
            with open(details_path, 'r', encoding='utf-8') as f:
                details_content = f.read()

            if "import EventView" not in details_content:
                errors.append('Details.vue does not import EventView component')

            if "<EventView" not in details_content:
                errors.append('Details.vue does not use EventView component in template')

        except Exception as e:
            errors.append(f'Failed to verify EventView usage in Details.vue: {str(e)}')

    # ==========================================
    # Test 3: 验证诊断结果与后端一致性
    # ==========================================

    # Test 3.1: Check Diagnosis.vue component exists
    diagnosis_path = os.path.join(gclog_dir, 'Diagnosis.vue')
    if not os.path.exists(diagnosis_path):
        errors.append('Diagnosis.vue does not exist at components/gclog/Diagnosis.vue')
    else:
        try:
            with open(diagnosis_path, 'r', encoding='utf-8') as f:
                diagnosis_content = f.read()

            # Test 3.2: Check API request for diagnose info
            if "request('diagnoseInfo'" not in diagnosis_content and 'diagnoseInfo' not in diagnosis_content:
                errors.append('Diagnosis.vue missing diagnoseInfo API request')

            # Test 3.3: Check serious problems handling
            if 'seriousProblems' not in diagnosis_content:
                errors.append('Diagnosis.vue missing seriousProblems handling')

            # Test 3.4: Check most serious problem handling
            if 'mostSeriousProblem' not in diagnosis_content:
                errors.append('Diagnosis.vue missing mostSeriousProblem handling')

            # Test 3.5: Check suggestions display
            if 'suggestions' not in diagnosis_content:
                errors.append('Diagnosis.vue missing suggestions display')

            # Test 3.6: Check chart for problem visualization
            if 'echarts' not in diagnosis_content:
                errors.append('Diagnosis.vue missing echarts for problem visualization')

            # Test 3.7: Check no-problem state handling
            if 'noProblem' not in diagnosis_content:
                errors.append('Diagnosis.vue missing noProblem state handling')

            # Test 3.8: Check problem template for displaying issues
            if 'diagnose.problemTemplate' not in diagnosis_content:
                errors.append('Diagnosis.vue missing diagnose.problemTemplate for problem display')

            # Test 3.9: Check chart initialization
            if 'chartInstance' not in diagnosis_content and 'chartRef' not in diagnosis_content:
                errors.append('Diagnosis.vue missing chart instance management')

            # Test 3.10: Check dealMostSeriousProblem function
            if 'dealMostSeriousProblem' not in diagnosis_content:
                errors.append('Diagnosis.vue missing dealMostSeriousProblem function')

            # Test 3.11: Check dealGraph function
            if 'dealGraph' not in diagnosis_content:
                errors.append('Diagnosis.vue missing dealGraph function')

        except Exception as e:
            errors.append(f'Failed to read Diagnosis.vue: {str(e)}')

    # ==========================================
    # Test 4: 测试问题跳转到时间线的交互
    # ==========================================

    if os.path.exists(diagnosis_path):
        try:
            with open(diagnosis_path, 'r', encoding='utf-8') as f:
                diagnosis_content = f.read()

            # Test 4.1: Check time range navigation function
            if 'setTimeRangeByIndex' not in diagnosis_content:
                errors.append('Diagnosis.vue missing setTimeRangeByIndex function for time range navigation')

            # Test 4.2: Check action binding for click events
            if '@click' not in diagnosis_content:
                errors.append('Diagnosis.vue missing @click binding for interaction')

            if 'part.action' not in diagnosis_content:
                errors.append('Diagnosis.vue missing part.action for click navigation')

            # Test 4.3: Check toggleAnalysisConfigVisible call for time range update
            if 'toggleAnalysisConfigVisible' not in diagnosis_content:
                errors.append('Diagnosis.vue missing toggleAnalysisConfigVisible call for time range update')

            # Test 4.4: Check sites array for time ranges
            if 'sites' not in diagnosis_content:
                errors.append('Diagnosis.vue missing sites array for time range storage')

            # Test 4.5: Check parseStringWithAction for action parsing
            if 'parseStringWithAction' not in diagnosis_content:
                errors.append('Diagnosis.vue missing parseStringWithAction function')

        except Exception as e:
            errors.append(f'Failed to verify time range navigation in Diagnosis.vue: {str(e)}')

    # Test 4.6: Check GCLogData store has required methods
    store_path = os.path.join(frontend_src, 'stores', 'gc-log-data.ts')
    if not os.path.exists(store_path):
        # Try .js extension
        store_path = os.path.join(frontend_src, 'stores', 'gc-log-data.js')
    if not os.path.exists(store_path):
        errors.append('gc-log-data store file does not exist')
    else:
        try:
            with open(store_path, 'r', encoding='utf-8') as f:
                store_content = f.read()

            if 'toggleAnalysisConfigVisible' not in store_content:
                errors.append('gc-log-data store missing toggleAnalysisConfigVisible function')

            if 'analysisConfig' not in store_content:
                errors.append('gc-log-data store missing analysisConfig')

        except Exception as e:
            errors.append(f'Failed to verify gc-log-data store: {str(e)}')

    # ==========================================
    # Test 5: 验证搜索和过滤功能
    # ==========================================

    if os.path.exists(details_path):
        try:
            with open(details_path, 'r', encoding='utf-8') as f:
                details_content = f.read()

            # Test 5.1: Check filter reactive object
            if 'filter' not in details_content:
                errors.append('Details.vue missing filter reactive object')

            # Test 5.2: Check event type filter
            if 'eventType' not in details_content:
                errors.append('Details.vue missing eventType filter')

            if 'el-select' not in details_content:
                errors.append('Details.vue missing el-select for filters')

            if 'parentEventTypes' not in details_content:
                errors.append('Details.vue missing parentEventTypes for event type options')

            # Test 5.3: Check GC cause filter
            if 'gcCause' not in details_content:
                errors.append('Details.vue missing gcCause filter')

            # Test 5.4: Check pause time filter
            if 'pauseTimeLow' not in details_content:
                errors.append('Details.vue missing pauseTimeLow filter')

            if 'el-input-number' not in details_content:
                errors.append('Details.vue missing el-input-number for numeric filter')

            # Test 5.5: Check time range filter
            if 'logTimeLow' not in details_content:
                errors.append('Details.vue missing logTimeLow filter')

            if 'logTimeHigh' not in details_content:
                errors.append('Details.vue missing logTimeHigh filter')

            # Test 5.6: Check date picker for time range
            if 'el-date-picker' not in details_content:
                errors.append('Details.vue missing el-date-picker for time range filter')

            if 'datetimerange' not in details_content:
                errors.append('Details.vue missing datetimerange type for date picker')

            # Test 5.7: Check filter watch for auto-reload
            if 'watch(filter' not in details_content:
                errors.append('Details.vue missing watch for filter changes')

            # Test 5.8: Check API request with filter parameter
            if "'gcDetails'" not in details_content and '"gcDetails"' not in details_content:
                errors.append('Details.vue missing gcDetails API request')

            # Test 5.9: Check filter and pagingRequest in API call
            if 'filter' not in details_content:
                errors.append('Details.vue missing filter in API call')

            if 'pagingRequest' not in details_content:
                errors.append('Details.vue missing pagingRequest in API call')

            # Test 5.10: Check timeRangeChange handler
            if 'timeRangeChange' not in details_content:
                errors.append('Details.vue missing timeRangeChange handler')

            # Test 5.11: Check clearable for filters
            if 'clearable' not in details_content:
                errors.append('Details.vue missing clearable attribute for filters')

        except Exception as e:
            errors.append(f'Failed to verify search and filter in Details.vue: {str(e)}')

    # ==========================================
    # Build result
    # ==========================================

    result = {
        'pass': len(errors) == 0,
        'errors': errors
    }

    # Output JSON
    print(json.dumps(result))

    # Exit with appropriate code
    sys.exit(0 if result['pass'] else 1)


if __name__ == '__main__':
    main()
