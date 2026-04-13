const Actions = {
    confirmUid() {
        const uid = document.getElementById('modalUidInput').value.trim();
        if (!uid) {
            alert('请输入用户ID');
            return;
        }
        State.setCurrentUid(uid);
        document.getElementById('uidModal').classList.add('hidden');
        API.getBalance();
        Transactions.refresh();
    },

    async recharge() {
        const amount = parseInt(document.getElementById('rechargeAmount').value);
        if (!amount || amount <= 0) {
            UI.showResult({ error: '请输入有效的充值金额' }, true);
            return;
        }
        const expireSec = parseInt(document.getElementById('expireSec').value) || 86400;
        await API.recharge(amount, expireSec);
        document.getElementById('rechargeAmount').value = '';
    },

    quickRecharge(amount) {
        document.getElementById('rechargeAmount').value = amount;
        this.recharge();
    },

    async consume() {
        const amount = parseInt(document.getElementById('consumeAmount').value);
        if (!amount || amount <= 0) {
            UI.showResult({ error: '请输入有效的消费金额' }, true);
            return;
        }
        await API.consume(amount);
        document.getElementById('consumeAmount').value = '';
    },

    quickConsume(amount) {
        document.getElementById('consumeAmount').value = amount;
        this.consume();
    },

    async transfer() {
        const toUid = document.getElementById('toUid').value.trim();
        const amount = parseInt(document.getElementById('transferAmount').value);
        
        if (!toUid) {
            UI.showResult({ error: '请输入目标用户ID' }, true);
            return;
        }
        if (!amount || amount <= 0) {
            UI.showResult({ error: '请输入有效的转账金额' }, true);
            return;
        }
        
        await API.transfer(toUid, amount);
        document.getElementById('toUid').value = '';
        document.getElementById('transferAmount').value = '';
    },

    async refund() {
        const transactionId = document.getElementById('transactionId').value.trim();
        if (!transactionId) {
            UI.showResult({ error: '请输入交易号' }, true);
            return;
        }
        await API.refund(transactionId);
        document.getElementById('transactionId').value = '';
    },

    quickRefund(transactionId) {
        document.getElementById('transactionId').value = transactionId;
        this.refund();
    },

    async clearData() {
        if (!confirm('确定要清除当前用户的所有数据吗？')) {
            return;
        }
        await API.clearData();
    },

    initEventListeners() {
        document.getElementById('modalUidInput').addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                Actions.confirmUid();
            }
        });
    }
};
