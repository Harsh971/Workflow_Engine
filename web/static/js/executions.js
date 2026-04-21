class ExecutionManager {
    constructor() {
        this.initEventListeners();
    }

    initEventListeners() {
        document.getElementById('closeExecutionBtn').addEventListener('click', () => {
            this.closeExecutionModal();
        });
    }

    async openExecutionDetails(executionId) {
        try {
            const response = await api.getExecution(executionId);
            const execution = response.data;

            const detailsDiv = document.getElementById('executionDetails');
            detailsDiv.innerHTML = `
                <div style="background: var(--background); padding: 1rem; border-radius: 0.5rem; margin-bottom: 1.5rem;">
                    <h4 style="margin-bottom: 1rem;">Execution Information</h4>
                    <div style="display: grid; gap: 0.5rem;">
                        <div><strong>ID:</strong> ${execution.id}</div>
                        <div><strong>Status:</strong> <span class="execution-status ${execution.status}">${execution.status}</span></div>
                        <div><strong>Started:</strong> ${new Date(execution.started_at).toLocaleString()}</div>
                        ${execution.completed_at ? `<div><strong>Completed:</strong> ${new Date(execution.completed_at).toLocaleString()}</div>` : ''}
                        ${execution.error ? `<div><strong>Error:</strong> <span style="color: var(--danger-color);">${execution.error}</span></div>` : ''}
                    </div>
                    ${execution.trigger_data && Object.keys(execution.trigger_data).length > 0 ? `
                        <div style="margin-top: 1rem;">
                            <strong>Trigger Data:</strong>
                            <pre style="background: var(--surface); padding: 0.75rem; border-radius: 0.25rem; margin-top: 0.5rem; overflow-x: auto; font-size: 0.75rem;">${JSON.stringify(execution.trigger_data, null, 2)}</pre>
                        </div>
                    ` : ''}
                </div>
            `;

            const logsDiv = document.getElementById('executionLogs');
            if (execution.logs && execution.logs.length > 0) {
                logsDiv.innerHTML = `
                    <h4 style="margin-bottom: 1rem;">Execution Logs</h4>
                    ${execution.logs.map(log => this.renderLog(log)).join('')}
                `;
            } else {
                logsDiv.innerHTML = '<p style="color: var(--text-secondary);">No logs available</p>';
            }

            document.getElementById('executionModal').classList.add('show');
        } catch (error) {
            showToast(error.message, 'error');
        }
    }

    renderLog(log) {
        const duration = log.completed_at 
            ? ((new Date(log.completed_at) - new Date(log.started_at)) / 1000).toFixed(2) + 's'
            : 'Running...';

        return `
            <div class="log-item ${log.status}">
                <div class="log-header">
                    <span class="log-step-name">${log.step_name}</span>
                    <span class="execution-status ${log.status}">${log.status}</span>
                </div>
                <div class="log-details">
                    <div><strong>Duration:</strong> ${duration}</div>
                    ${log.retry_count > 0 ? `<div><strong>Retries:</strong> ${log.retry_count}</div>` : ''}
                    <div><strong>Started:</strong> ${new Date(log.started_at).toLocaleString()}</div>
                    ${log.completed_at ? `<div><strong>Completed:</strong> ${new Date(log.completed_at).toLocaleString()}</div>` : ''}
                </div>
                ${log.error ? `
                    <div style="margin-top: 0.75rem; padding: 0.75rem; background: #FEE2E2; color: var(--danger-color); border-radius: 0.25rem; font-size: 0.875rem;">
                        <strong>Error:</strong> ${log.error}
                    </div>
                ` : ''}
                ${log.input && Object.keys(log.input).length > 0 ? `
                    <details style="margin-top: 0.75rem;">
                        <summary style="cursor: pointer; font-weight: 500; margin-bottom: 0.5rem;">Input</summary>
                        <div class="log-output">${JSON.stringify(log.input, null, 2)}</div>
                    </details>
                ` : ''}
                ${log.output && Object.keys(log.output).length > 0 ? `
                    <details style="margin-top: 0.75rem;">
                        <summary style="cursor: pointer; font-weight: 500; margin-bottom: 0.5rem;">Output</summary>
                        <div class="log-output">${JSON.stringify(log.output, null, 2)}</div>
                    </details>
                ` : ''}
            </div>
        `;
    }

    closeExecutionModal() {
        document.getElementById('executionModal').classList.remove('show');
    }
}

const executionManager = new ExecutionManager();
