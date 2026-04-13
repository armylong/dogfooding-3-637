// API模块 - 处理所有后端接口调用
const API_BASE = 'http://localhost/yangfen';

class YangfenAPI {
    constructor() {
        this.currentUid = '';
    }

    setUid(uid) {
        this.currentUid = uid;
    }

    getUid() {
        return this.currentUid;
    }

    async apiCall(action, params = {}) {
        const uid = this.getUid();
        if (!uid) {
            return { error: '请输入用户ID', errorCode: -1 };
        }

        const url = `${API_BASE}/${action}?uid=${encodeURIComponent(uid)}`;
        
        try {
            const response = await fetch(url, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ uid, ...params })
            });
            
            const data = await response.json();
            return data;
        } catch (error) {
            return { error: error.message, errorCode: -1 };
        }
    }

    async getBalance() {
        const uid = this.getUid();
        if (!uid) return null;

        try {
            const response = await fetch(`${API_BASE}/getBalance?uid=${encodeURIComponent(uid)}`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ uid })
            });
            return await response.json();
        } catch (error) {
            console.error('获取余额失败:', error);
            return null;
        }
    }

    async recharge(amount, expireSec = 86400) {
        return await this.apiCall('recharge', { amount, expire_sec: expireSec });
    }

    async consume(amount) {
        return await this.apiCall('consume', { amount });
    }

    async transfer(toUid, amount) {
        return await this.apiCall('transfer', { toUid, amount });
    }

    async refund(transactionId) {
        return await this.apiCall('refund', { transactionId });
    }

    async getTransactions() {
        return await this.apiCall('getTransactions');
    }

    async getTransactionsWithPage(params = {}) {
        const uid = this.getUid();
        if (!uid) return null;

        const queryParams = new URLSearchParams({ uid });
        if (params.type) queryParams.append('type', params.type);
        if (params.page) queryParams.append('page', params.page);
        if (params.pageSize) queryParams.append('pageSize', params.pageSize);
        if (params.orderBy) queryParams.append('orderBy', params.orderBy);
        if (params.order) queryParams.append('order', params.order);

        try {
            const response = await fetch(`${API_BASE}/getTransactionsWithPage?${queryParams.toString()}`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ uid, ...params })
            });
            return await response.json();
        } catch (error) {
            console.error('获取交易记录失败:', error);
            return null;
        }
    }

    async clearData() {
        return await this.apiCall('clearData');
    }
}

const api = new YangfenAPI();
