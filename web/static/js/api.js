const API_BASE_URL = '/api/v1';

class APIClient {
    constructor() {
        this.token = localStorage.getItem('token');
    }

    setToken(token) {
        this.token = token;
        localStorage.setItem('token', token);
    }

    clearToken() {
        this.token = null;
        localStorage.removeItem('token');
    }

    getHeaders() {
        const headers = {
            'Content-Type': 'application/json',
        };
        if (this.token) {
            headers['Authorization'] = `Bearer ${this.token}`;
        }
        return headers;
    }

    async request(endpoint, options = {}) {
        const url = `${API_BASE_URL}${endpoint}`;
        const config = {
            ...options,
            headers: this.getHeaders(),
        };

        try {
            const response = await fetch(url, config);
            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || 'Request failed');
            }

            return data;
        } catch (error) {
            console.error('API Error:', error);
            throw error;
        }
    }

    // Auth endpoints
    async register(email, password, name) {
        return this.request('/auth/register', {
            method: 'POST',
            body: JSON.stringify({ email, password, name }),
        });
    }

    async login(email, password) {
        return this.request('/auth/login', {
            method: 'POST',
            body: JSON.stringify({ email, password }),
        });
    }

    // Workflow endpoints
    async getWorkflows() {
        return this.request('/workflows');
    }

    async getWorkflow(id) {
        return this.request(`/workflows/${id}`);
    }

    async createWorkflow(workflow) {
        return this.request('/workflows', {
            method: 'POST',
            body: JSON.stringify(workflow),
        });
    }

    async updateWorkflow(id, workflow) {
        return this.request(`/workflows/${id}`, {
            method: 'PUT',
            body: JSON.stringify(workflow),
        });
    }

    async deleteWorkflow(id) {
        return this.request(`/workflows/${id}`, {
            method: 'DELETE',
        });
    }

    async activateWorkflow(id) {
        return this.request(`/workflows/${id}/activate`, {
            method: 'POST',
        });
    }

    async deactivateWorkflow(id) {
        return this.request(`/workflows/${id}/deactivate`, {
            method: 'POST',
        });
    }

    async triggerWorkflow(workflowId, triggerData = {}) {
        return this.request(`/workflows/${workflowId}/trigger`, {
            method: 'POST',
            body: JSON.stringify({ trigger_data: triggerData }),
        });
    }

    async getWorkflowExecutions(workflowId, limit = 20, offset = 0) {
        return this.request(`/workflows/${workflowId}/executions?limit=${limit}&offset=${offset}`);
    }

    // Execution endpoints
    async getExecution(id) {
        return this.request(`/executions/${id}`);
    }

    async getExecutionLogs(id) {
        return this.request(`/executions/${id}/logs`);
    }

    // Health check
    async healthCheck() {
        return this.request('/health');
    }
}

const api = new APIClient();
