// 主应用模块 - 协调所有组件
class YangfenApp {
    constructor() {
        this.initialized = false;
    }

    init() {
        this.showUidModal();
        this.initComponents();
        this.bindEvents();
        this.initialized = true;
    }

    showUidModal() {
        const modal = document.getElementById('uidModal');
        const modalInput = document.getElementById('modalUidInput');
        
        modal.classList.remove('hidden');
        modalInput.focus();
    }

    initComponents() {
        pagination = new Pagination('paginationContainer', (page) => {
            transactionList.goToPage(page);
        });

        transactionList = new TransactionList('transactionList', 'transactionFilters');
        transactionList.init();
        transactionList.setRefundHandler((transactionId) => {
            this.quickRefund(transactionId);
        });
    }

    bindEvents() {
        document.getElementById('modalUidInput').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.confirmUid();
            }
        });
    }

    confirmUid() {
        const uid = document.getElementById('modalUidInput').value.trim();
        if (!uid) {
            alert('请输入用户ID');
            return;
        }
        
        api.setUid(uid);
        document.getElementById('uidDisplay').textContent = uid;
        document.getElementById('uidModal').classList.add('hidden');
        
        this.refreshBalance();
        transactionList.loadTransactions();
    }

    showResult(data, isError = false) {
        const panel = document.getElementById('resultPanel');
        panel.style.display = 'block';
        panel.className = 'result-panel ' + (isError ? 'result-error' : 'result-success');
        panel.textContent = JSON.stringify(data, null, 2);
    }

    async refreshBalance() {
        const data = await api.getBalance();
        if (data && data.responseData) {
            document.getElementById('currentBalance').textContent = data.responseData.balance;
        }
    }

    async recharge() {
        const amount = parseInt(document.getElementById('rechargeAmount').value);
        if (!amount || amount <= 0) {
            this.showResult({ error: '请输入有效的充值金额' }, true);
            return;
        }
        
        const expireSec = parseInt(document.getElementById('expireSec').value) || 86400;
        const data = await api.recharge(amount, expireSec);
        
        this.showResult(data, data.errorCode !== 0 && data.errorCode !== undefined);
        document.getElementById('rechargeAmount').value = '';
        
        this.refreshBalance();
        transactionList.refresh();
    }

    quickRecharge(amount) {
        document.getElementById('rechargeAmount').value = amount;
        this.recharge();
    }

    async consume() {
        const amount = parseInt(document.getElementById('consumeAmount').value);
        if (!amount || amount <= 0) {
            this.showResult({ error: '请输入有效的消费金额' }, true);
            return;
        }
        
        const data = await api.consume(amount);
        this.showResult(data, data.errorCode !== 0 && data.errorCode !== undefined);
        document.getElementById('consumeAmount').value = '';
        
        this.refreshBalance();
        transactionList.refresh();
    }

    quickConsume(amount) {
        document.getElementById('consumeAmount').value = amount;
        this.consume();
    }

    async transfer() {
        const toUid = document.getElementById('toUid').value.trim();
        const amount = parseInt(document.getElementById('transferAmount').value);
        
        if (!toUid) {
            this.showResult({ error: '请输入目标用户ID' }, true);
            return;
        }
        if (!amount || amount <= 0) {
            this.showResult({ error: '请输入有效的转账金额' }, true);
            return;
        }
        
        const data = await api.transfer(toUid, amount);
        this.showResult(data, data.errorCode !== 0 && data.errorCode !== undefined);
        document.getElementById('toUid').value = '';
        document.getElementById('transferAmount').value = '';
        
        this.refreshBalance();
        transactionList.refresh();
    }

    async refund() {
        const transactionId = document.getElementById('transactionId').value.trim();
        if (!transactionId) {
            this.showResult({ error: '请输入交易号' }, true);
            return;
        }
        
        const data = await api.refund(transactionId);
        this.showResult(data, data.errorCode !== 0 && data.errorCode !== undefined);
        document.getElementById('transactionId').value = '';
        
        this.refreshBalance();
        transactionList.refresh();
    }

    quickRefund(transactionId) {
        document.getElementById('transactionId').value = transactionId;
        this.refund();
    }

    async clearData() {
        if (!confirm('确定要清除当前用户的所有数据吗？')) {
            return;
        }
        
        const data = await api.clearData();
        this.showResult(data, data.errorCode !== 0 && data.errorCode !== undefined);
        
        this.refreshBalance();
        transactionList.refresh();
    }
}

const app = new YangfenApp();

document.addEventListener('DOMContentLoaded', () => {
    app.init();
});
