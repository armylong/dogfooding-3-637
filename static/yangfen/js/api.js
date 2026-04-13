const API_BASE = '/yangfen';

async function apiCall(action, params = {}) {
    const uid = State.getCurrentUid();
    if (!uid) {
        UI.showResult({ error: '请输入用户ID' }, true);
        return null;
    }

    const url = `${API_BASE}/${action}`;
    
    try {
        const response = await fetch(url, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ uid, ...params })
        });
        
        const data = await response.json();
        UI.showResult(data, data.errorCode !== 0 && data.errorCode !== undefined);
        return data;
    } catch (error) {
        UI.showResult({ error: error.message }, true);
        return null;
    }
}

const API = {
    async getBalance() {
        const uid = State.getCurrentUid();
        if (!uid) return;

        try {
            const response = await fetch(`${API_BASE}/getBalance`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ uid })
            });
            const data = await response.json();
            if (data.responseData) {
                UI.updateBalance(data.responseData.balance);
            }
        } catch (error) {
            console.error('获取余额失败:', error);
        }
    },

    async getTransactions(query = {}) {
        const uid = State.getCurrentUid();
        if (!uid) return;

        try {
            const response = await fetch(`${API_BASE}/getTransactions`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ uid, ...query })
            });
            const data = await response.json();
            return data.responseData;
        } catch (error) {
            console.error('获取交易记录失败:', error);
            return null;
        }
    },

    async recharge(amount, expireSec) {
        const result = await apiCall('recharge', { amount, expire_sec: expireSec });
        if (result) {
            this.getBalance();
            Transactions.refresh();
        }
        return result;
    },

    async consume(amount) {
        const result = await apiCall('consume', { amount });
        if (result) {
            this.getBalance();
            Transactions.refresh();
        }
        return result;
    },

    async transfer(toUid, amount) {
        const result = await apiCall('transfer', { toUid, amount });
        if (result) {
            this.getBalance();
            Transactions.refresh();
        }
        return result;
    },

    async refund(transactionId) {
        const result = await apiCall('refund', { transactionId });
        if (result) {
            this.getBalance();
            Transactions.refresh();
        }
        return result;
    },

    async clearData() {
        const result = await apiCall('clearData', {});
        if (result) {
            this.getBalance();
            Transactions.refresh();
        }
        return result;
    }
};
