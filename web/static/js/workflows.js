class WorkflowManager {
    constructor() {
        this.workflows = [];
        this.currentWorkflow = null;
        this.currentWorkflowId = null;
        this.triggerWorkflowId = null;
        this.stepCounter = 0;
        this.initEventListeners();
    }

    initEventListeners() {
        document.getElementById('createWorkflowBtn').addEventListener('click', () => {
            this.openWorkflowModal();
        });

        document.getElementById('closeModalBtn').addEventListener('click', () => {
            this.closeWorkflowModal();
        });

        document.getElementById('cancelWorkflowBtn').addEventListener('click', () => {
            this.closeWorkflowModal();
        });

        document.getElementById('workflowForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleWorkflowSubmit();
        });

        document.getElementById('addStepBtn').addEventListener('click', () => {
            this.addStep();
        });

        document.getElementById('closeDetailsBtn').addEventListener('click', () => {
            this.closeDetailsModal();
        });

        document.getElementById('closeTriggerBtn').addEventListener('click', () => {
            this.closeTriggerModal();
        });

        document.getElementById('cancelTriggerBtn').addEventListener('click', () => {
            this.closeTriggerModal();
        });

        document.getElementById('triggerForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleTrigger();
        });

        document.querySelectorAll('.tab-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                const tab = e.target.dataset.tab;
                this.switchTab(tab);
            });
        });

        document.getElementById('triggerType').addEventListener('change', () => {
            this.handleTriggerTypeChange();
        });
    }

    async loadWorkflows() {
        const listDiv = document.getElementById('workflowsList');
        listDiv.innerHTML = '<div class="loading">Loading workflows...</div>';

        try {
            const response = await api.getWorkflows();
            this.workflows = response.data || [];
            this.renderWorkflows();
        } catch (error) {
            listDiv.innerHTML = '<div class="error-message show">Failed to load workflows</div>';
        }
    }

    renderWorkflows() {
        const listDiv = document.getElementById('workflowsList');
        
        if (this.workflows.length === 0) {
            listDiv.innerHTML = '<div class="loading">No workflows yet. Create your first workflow!</div>';
            return;
        }

        listDiv.innerHTML = this.workflows.map(workflow => {
            let triggerInfo = `🔔 ${workflow.trigger_type}`;
            let scheduleStatus = '';
            
            if (workflow.trigger_type === 'schedule' && workflow.config?.schedule) {
                const interval = workflow.config.schedule.interval_seconds;
                const hours = Math.floor(interval / 3600);
                const minutes = Math.floor((interval % 3600) / 60);
                let intervalText = '';
                if (hours > 0) intervalText += `${hours}h `;
                if (minutes > 0) intervalText += `${minutes}m`;
                triggerInfo = `⏰ Every ${intervalText || `${interval}s`}`;
                
                // Show schedule status
                const enabled = workflow.config.schedule.enabled;
                const nextRun = workflow.config.schedule.next_run_time;
                if (enabled && nextRun) {
                    const nextRunDate = new Date(nextRun);
                    const now = new Date();
                    const diffMs = nextRunDate - now;
                    const diffMins = Math.floor(diffMs / 60000);
                    
                    if (diffMins > 0) {
                        scheduleStatus = `<small style="display: block; color: var(--success-color); margin-top: 0.25rem;">⏱️ Next run in ${diffMins} min</small>`;
                    } else {
                        scheduleStatus = `<small style="display: block; color: var(--warning-color); margin-top: 0.25rem;">⏱️ Running soon...</small>`;
                    }
                } else if (workflow.status === 'active') {
                    scheduleStatus = `<small style="display: block; color: var(--text-secondary); margin-top: 0.25rem;">⏱️ Waiting to be triggered</small>`;
                }
            } else if (workflow.trigger_type === 'webhook') {
                triggerInfo = '🔗 GitHub Webhook';
            }
            
            return `
                <div class="workflow-card" onclick="workflowManager.openDetails('${workflow.id}')">
                    <div class="workflow-header">
                        <h3 class="workflow-title">${workflow.name}</h3>
                        <span class="workflow-status ${workflow.status}">${workflow.status}</span>
                    </div>
                    <p class="workflow-description">${workflow.description || 'No description'}</p>
                    <div class="workflow-meta">
                        <span>📋 ${workflow.steps?.length || 0} steps</span>
                        <span>${triggerInfo}${scheduleStatus}</span>
                    </div>
                    <div class="workflow-actions" onclick="event.stopPropagation()">
                        ${workflow.status === 'active' 
                            ? `<button class="btn btn-sm btn-secondary" onclick="workflowManager.deactivateWorkflow('${workflow.id}')">Deactivate</button>`
                            : `<button class="btn btn-sm btn-success" onclick="workflowManager.activateWorkflow('${workflow.id}')">Activate</button>`
                        }
                        ${workflow.trigger_type === 'webhook' 
                            ? `<button class="btn btn-sm btn-primary" onclick="event.stopPropagation(); workflowManager.showWebhookInfoModal('${workflow.id}')">Webhook</button>`
                            : workflow.trigger_type === 'schedule'
                                ? '' // No trigger button for scheduled workflows
                                : `<button class="btn btn-sm btn-primary" onclick="workflowManager.openTriggerModal('${workflow.id}')">Trigger</button>`
                        }
                        <button class="btn btn-sm btn-danger" onclick="workflowManager.deleteWorkflow('${workflow.id}')">Delete</button>
                    </div>
                </div>
            `;
        }).join('');
    }

    openWorkflowModal(workflow = null) {
        this.currentWorkflow = workflow;
        this.stepCounter = 0;
        
        const modal = document.getElementById('workflowModal');
        const title = document.getElementById('modalTitle');
        const form = document.getElementById('workflowForm');
        
        title.textContent = workflow ? 'Edit Workflow' : 'Create Workflow';
        form.reset();
        document.getElementById('stepsList').innerHTML = '';
        document.getElementById('workflowError').classList.remove('show');
        
        document.getElementById('scheduleConfig').style.display = 'none';
        document.getElementById('webhookInfo').style.display = 'none';

        if (workflow) {
            document.getElementById('workflowName').value = workflow.name;
            document.getElementById('workflowDescription').value = workflow.description || '';
            document.getElementById('triggerType').value = workflow.trigger_type;
            
            if (workflow.trigger_type === 'schedule') {
                this.showScheduleConfig(workflow.config?.schedule);
            }
            
            if (workflow.trigger_type === 'webhook' && workflow.config?.webhook_url) {
                this.showWebhookInfo(workflow.id);
            }
            
            if (workflow.steps) {
                workflow.steps.forEach(step => {
                    this.addStep(step);
                });
            }
        } else {
            this.addStep();
        }

        modal.classList.add('show');
    }

    closeWorkflowModal() {
        document.getElementById('workflowModal').classList.remove('show');
    }

    handleTriggerTypeChange() {
        const triggerType = document.getElementById('triggerType').value;
        const scheduleConfig = document.getElementById('scheduleConfig');
        const webhookInfo = document.getElementById('webhookInfo');
        
        scheduleConfig.style.display = 'none';
        webhookInfo.style.display = 'none';
        
        if (triggerType === 'schedule') {
            scheduleConfig.style.display = 'block';
        } else if (triggerType === 'webhook') {
            webhookInfo.innerHTML = '<p style="color: var(--text-secondary); font-style: italic;">Webhook URL will be generated after workflow creation. You can then configure it in GitHub.</p>';
            webhookInfo.style.display = 'block';
        }
    }

    showScheduleConfig(scheduleData = null) {
        const configDiv = document.getElementById('scheduleConfig');
        configDiv.style.display = 'block';
        
        const intervalValue = scheduleData?.interval_seconds || 3600;
        document.getElementById('scheduleInterval').value = intervalValue;
    }

    async showWebhookInfo(workflowId) {
        try {
            const response = await api.request(`/workflows/${workflowId}/webhook-info`);
            if (response.success && response.data) {
                const webhookInfoDiv = document.getElementById('webhookInfo');
                webhookInfoDiv.innerHTML = `
                    <div style="background: var(--background); padding: 1rem; border-radius: 0.5rem;">
                        <h4 style="margin-bottom: 0.75rem;">GitHub Webhook Configuration</h4>
                        <div style="margin-bottom: 1rem;">
                            <label style="font-weight: 600; display: block; margin-bottom: 0.25rem;">Webhook URL:</label>
                            <div style="display: flex; gap: 0.5rem;">
                                <input type="text" readonly value="${response.data.webhook_url}" 
                                       style="flex: 1; font-family: monospace; font-size: 0.875rem;" 
                                       id="webhookUrlInput">
                                <button type="button" class="btn btn-sm btn-secondary" onclick="workflowManager.copyWebhookUrl()">
                                    Copy
                                </button>
                            </div>
                        </div>
                        <div style="margin-bottom: 1rem;">
                            <label style="font-weight: 600; display: block; margin-bottom: 0.25rem;">Webhook Secret:</label>
                            <div style="display: flex; gap: 0.5rem;">
                                <input type="password" readonly value="${response.data.webhook_secret}" 
                                       style="flex: 1; font-family: monospace; font-size: 0.875rem;" 
                                       id="webhookSecretInput">
                                <button type="button" class="btn btn-sm btn-secondary" onclick="workflowManager.toggleSecretVisibility()">
                                    Show
                                </button>
                            </div>
                        </div>
                        <details style="margin-top: 1rem;">
                            <summary style="cursor: pointer; font-weight: 600;">Setup Instructions</summary>
                            <ol style="margin-top: 0.5rem; padding-left: 1.5rem; line-height: 1.8;">
                                ${Object.values(response.data.instructions).map(instruction => 
                                    `<li>${instruction}</li>`
                                ).join('')}
                            </ol>
                        </details>
                    </div>
                `;
                webhookInfoDiv.style.display = 'block';
            }
        } catch (error) {
            console.error('Failed to load webhook info:', error);
        }
    }

    copyWebhookUrl() {
        const input = document.getElementById('webhookUrlInput');
        input.select();
        document.execCommand('copy');
        showToast('Webhook URL copied to clipboard', 'success');
    }

    toggleSecretVisibility() {
        const input = document.getElementById('webhookSecretInput');
        const button = event.target;
        if (input.type === 'password') {
            input.type = 'text';
            button.textContent = 'Hide';
        } else {
            input.type = 'password';
            button.textContent = 'Show';
        }
    }

    async showWebhookInfoModal(workflowId) {
        try {
            const response = await api.request(`/workflows/${workflowId}/webhook-info`);
            if (response.success && response.data) {
                const message = `Webhook URL:\n${response.data.webhook_url}\n\nWebhook Secret:\n${response.data.webhook_secret}\n\nCopy these values and configure them in your GitHub repository settings under Webhooks.`;
                alert(message);
            }
        } catch (error) {
            showToast('Failed to load webhook info', 'error');
        }
    }

    addStep(step = null) {
        const stepIndex = this.stepCounter++;
        const stepsList = document.getElementById('stepsList');
        
        const stepDiv = document.createElement('div');
        stepDiv.className = 'step-item';
        stepDiv.dataset.stepIndex = stepIndex;
        
        stepDiv.innerHTML = `
            <div class="step-header">
                <span class="step-number">${stepIndex + 1}</span>
                <button type="button" class="remove-step" onclick="workflowManager.removeStep(${stepIndex})">×</button>
            </div>
            <div class="form-group">
                <label>Step Name</label>
                <input type="text" class="step-name" value="${step?.name || ''}" required>
            </div>
            <div class="form-group">
                <label>Action Type</label>
                <select class="step-action" required onchange="workflowManager.updateStepConfig(${stepIndex})">
                    <option value="http" ${step?.action_type === 'http' ? 'selected' : ''}>HTTP Request</option>
                    <option value="delay" ${step?.action_type === 'delay' ? 'selected' : ''}>Delay</option>
                    <option value="log" ${step?.action_type === 'log' ? 'selected' : ''}>Log Message</option>
                </select>
            </div>
            <div class="step-config-${stepIndex}">
                ${this.renderStepConfig(step?.action_type || 'http', step?.config || {})}
            </div>
        `;
        
        stepsList.appendChild(stepDiv);
    }

    renderStepConfig(actionType, config) {
        switch (actionType) {
            case 'http':
                return `
                    <div class="form-group">
                        <label>URL</label>
                        <input type="url" class="step-config-url" value="${config.url || ''}" required>
                    </div>
                    <div class="form-group">
                        <label>Method</label>
                        <select class="step-config-method">
                            <option value="GET" ${config.method === 'GET' ? 'selected' : ''}>GET</option>
                            <option value="POST" ${config.method === 'POST' ? 'selected' : ''}>POST</option>
                            <option value="PUT" ${config.method === 'PUT' ? 'selected' : ''}>PUT</option>
                            <option value="DELETE" ${config.method === 'DELETE' ? 'selected' : ''}>DELETE</option>
                        </select>
                    </div>
                `;
            case 'delay':
                return `
                    <div class="form-group">
                        <label>Duration (seconds)</label>
                        <input type="number" class="step-config-duration" value="${config.duration || 1}" min="1" required>
                    </div>
                `;
            case 'log':
                return `
                    <div class="form-group">
                        <label>Log Message</label>
                        <textarea class="step-config-message" rows="2" required>${config.message || ''}</textarea>
                    </div>
                    <div class="form-group">
                        <label>Log Level</label>
                        <select class="step-config-level">
                            <option value="info" ${config.level === 'info' ? 'selected' : ''}>Info</option>
                            <option value="warn" ${config.level === 'warn' ? 'selected' : ''}>Warning</option>
                            <option value="error" ${config.level === 'error' ? 'selected' : ''}>Error</option>
                        </select>
                    </div>
                `;
            default:
                return '';
        }
    }

    updateStepConfig(stepIndex) {
        const stepDiv = document.querySelector(`[data-step-index="${stepIndex}"]`);
        const actionType = stepDiv.querySelector('.step-action').value;
        const configDiv = stepDiv.querySelector(`.step-config-${stepIndex}`);
        configDiv.innerHTML = this.renderStepConfig(actionType, {});
    }

    removeStep(stepIndex) {
        const stepDiv = document.querySelector(`[data-step-index="${stepIndex}"]`);
        stepDiv.remove();
        
        document.querySelectorAll('.step-number').forEach((num, index) => {
            num.textContent = index + 1;
        });
    }

    async handleWorkflowSubmit() {
        const name = document.getElementById('workflowName').value;
        const description = document.getElementById('workflowDescription').value;
        const triggerType = document.getElementById('triggerType').value;
        const errorDiv = document.getElementById('workflowError');

        const steps = [];
        document.querySelectorAll('.step-item').forEach((stepDiv, index) => {
            const stepNameInput = stepDiv.querySelector('.step-name');
            const actionTypeInput = stepDiv.querySelector('.step-action');
            
            // Skip if elements are not found (defensive check)
            if (!stepNameInput || !actionTypeInput) {
                console.warn('Step input elements not found, skipping step', index);
                return;
            }
            
            const stepName = stepNameInput.value;
            const actionType = actionTypeInput.value;
            
            let config = {};
            switch (actionType) {
                case 'http':
                    const urlInput = stepDiv.querySelector('.step-config-url');
                    const methodInput = stepDiv.querySelector('.step-config-method');
                    if (urlInput && methodInput) {
                        config = {
                            url: urlInput.value,
                            method: methodInput.value,
                        };
                    }
                    break;
                case 'delay':
                    const durationInput = stepDiv.querySelector('.step-config-duration');
                    if (durationInput) {
                        config = {
                            duration: parseFloat(durationInput.value),
                        };
                    }
                    break;
                case 'log':
                    const messageInput = stepDiv.querySelector('.step-config-message');
                    const levelInput = stepDiv.querySelector('.step-config-level');
                    if (messageInput && levelInput) {
                        config = {
                            message: messageInput.value,
                            level: levelInput.value,
                        };
                    }
                    break;
            }

            // Order should start from 1, not 0, to avoid validation issues
            steps.push({ name: stepName, action_type: actionType, config, order: index + 1 });
        });

        if (steps.length === 0) {
            errorDiv.textContent = 'At least one step is required';
            errorDiv.classList.add('show');
            return;
        }

        const workflow = { 
            name, 
            description, 
            trigger_type: triggerType, 
            steps,
            config: {}
        };
        
        if (triggerType === 'schedule') {
            const scheduleIntervalInput = document.getElementById('scheduleInterval');
            if (!scheduleIntervalInput) {
                errorDiv.textContent = 'Schedule configuration error: interval input not found';
                errorDiv.classList.add('show');
                return;
            }
            
            const intervalSeconds = parseInt(scheduleIntervalInput.value);
            if (!intervalSeconds || intervalSeconds < 60) {
                errorDiv.textContent = 'Schedule interval must be at least 60 seconds';
                errorDiv.classList.add('show');
                return;
            }
            
            workflow.config = {
                schedule: {
                    interval_seconds: intervalSeconds,
                    start_time: new Date().toISOString(),
                    enabled: false,
                    last_run_time: null,
                    next_run_time: null
                }
            };
        }

        try {
            if (this.currentWorkflow) {
                await api.updateWorkflow(this.currentWorkflow.id, workflow);
                showToast('Workflow updated successfully', 'success');
            } else {
                const response = await api.createWorkflow(workflow);
                showToast('Workflow created successfully', 'success');
                
                if (triggerType === 'webhook' && response.data?.id) {
                    await this.showWebhookInfo(response.data.id);
                }
            }
            this.closeWorkflowModal();
            this.loadWorkflows();
        } catch (error) {
            errorDiv.textContent = error.message;
            errorDiv.classList.add('show');
        }
    }

    async deleteWorkflow(id) {
        if (!confirm('Are you sure you want to delete this workflow?')) {
            return;
        }

        try {
            await api.deleteWorkflow(id);
            showToast('Workflow deleted successfully', 'success');
            this.loadWorkflows();
        } catch (error) {
            showToast(error.message, 'error');
        }
    }

    async activateWorkflow(id) {
        try {
            await api.activateWorkflow(id);
            showToast('Workflow activated', 'success');
            this.loadWorkflows();
        } catch (error) {
            showToast(error.message, 'error');
        }
    }

    async deactivateWorkflow(id) {
        try {
            await api.deactivateWorkflow(id);
            showToast('Workflow deactivated', 'success');
            this.loadWorkflows();
        } catch (error) {
            showToast(error.message, 'error');
        }
    }

    async openDetails(id) {
        try {
            const response = await api.getWorkflow(id);
            const workflow = response.data;
            
            document.getElementById('detailsTitle').textContent = workflow.name;
            
            const detailsDiv = document.getElementById('workflowDetails');
            detailsDiv.innerHTML = `
                <div style="margin-bottom: 1.5rem;">
                    <p><strong>Status:</strong> <span class="workflow-status ${workflow.status}">${workflow.status}</span></p>
                    <p><strong>Trigger:</strong> ${workflow.trigger_type}</p>
                    <p><strong>Description:</strong> ${workflow.description || 'No description'}</p>
                </div>
            `;
            
            const stepsDiv = document.getElementById('workflowSteps');
            stepsDiv.innerHTML = workflow.steps?.map((step, index) => `
                <div class="step-item">
                    <div style="display: flex; align-items: center; gap: 0.5rem; margin-bottom: 0.5rem;">
                        <span class="step-number">${index + 1}</span>
                        <strong>${step.name}</strong>
                        <span style="color: var(--text-secondary); font-size: 0.875rem;">(${step.action_type})</span>
                    </div>
                    <pre style="background: var(--surface); padding: 0.5rem; border-radius: 0.25rem; font-size: 0.75rem; overflow-x: auto;">${JSON.stringify(step.config, null, 2)}</pre>
                </div>
            `).join('') || '<p>No steps defined</p>';
            
            this.currentWorkflowId = id;
            this.loadExecutions(id);
            
            document.getElementById('workflowDetailsModal').classList.add('show');
        } catch (error) {
            showToast(error.message, 'error');
        }
    }

    closeDetailsModal() {
        document.getElementById('workflowDetailsModal').classList.remove('show');
    }

    switchTab(tabName) {
        document.querySelectorAll('.tab-btn').forEach(btn => {
            btn.classList.remove('active');
        });
        document.querySelectorAll('.tab-content').forEach(content => {
            content.style.display = 'none';
        });
        
        document.querySelector(`[data-tab="${tabName}"]`).classList.add('active');
        document.getElementById(`${tabName}Tab`).style.display = 'block';
    }

    async loadExecutions(workflowId) {
        const listDiv = document.getElementById('executionsList');
        listDiv.innerHTML = '<div class="loading">Loading executions...</div>';

        try {
            const response = await api.getWorkflowExecutions(workflowId);
            const executions = response.data || [];
            
            if (executions.length === 0) {
                listDiv.innerHTML = '<p>No executions yet</p>';
                return;
            }

            listDiv.innerHTML = executions.map(execution => `
                <div class="execution-item" onclick="executionManager.openExecutionDetails('${execution.id}')">
                    <div class="execution-header">
                        <span><strong>ID:</strong> ${execution.id.substr(0, 8)}...</span>
                        <span class="execution-status ${execution.status}">${execution.status}</span>
                    </div>
                    <div style="font-size: 0.875rem; color: var(--text-secondary); margin-top: 0.5rem;">
                        <div>Started: ${new Date(execution.started_at).toLocaleString()}</div>
                        ${execution.completed_at ? `<div>Completed: ${new Date(execution.completed_at).toLocaleString()}</div>` : ''}
                        ${execution.error ? `<div style="color: var(--danger-color);">Error: ${execution.error}</div>` : ''}
                    </div>
                </div>
            `).join('');
        } catch (error) {
            listDiv.innerHTML = '<div class="error-message show">Failed to load executions</div>';
        }
    }

    openTriggerModal(workflowId) {
        this.triggerWorkflowId = workflowId;
        document.getElementById('triggerData').value = '{\n  "key": "value"\n}';
        document.getElementById('triggerError').classList.remove('show');
        document.getElementById('triggerModal').classList.add('show');
    }

    closeTriggerModal() {
        document.getElementById('triggerModal').classList.remove('show');
    }

    async handleTrigger() {
        const triggerDataText = document.getElementById('triggerData').value;
        const errorDiv = document.getElementById('triggerError');

        let triggerData = {};
        try {
            triggerData = JSON.parse(triggerDataText);
        } catch (error) {
            errorDiv.textContent = 'Invalid JSON';
            errorDiv.classList.add('show');
            return;
        }

        try {
            await api.triggerWorkflow(this.triggerWorkflowId, triggerData);
            showToast('Workflow triggered successfully', 'success');
            this.closeTriggerModal();
            if (this.currentWorkflowId) {
                setTimeout(() => this.loadExecutions(this.currentWorkflowId), 1000);
            }
        } catch (error) {
            errorDiv.textContent = error.message;
            errorDiv.classList.add('show');
        }
    }
}

window.workflowManager = new WorkflowManager();