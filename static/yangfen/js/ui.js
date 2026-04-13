const UI = {
    updateBalance(balance) {
        document.getElementById('currentBalance').textContent = balance;
    },

    showResult(data, isError = false) {
        const panel = document.getElementById('resultPanel');
        panel.style.display = 'block';
        panel.className = 'result-panel ' + (isError ? 'result-error' : 'result-success');
        panel.textContent = JSON.stringify(data, null, 2);
    },

    renderTransactionList(transactions) {
        const list = document.getElementById('transactionList');
        
        if (!transactions || transactions.length === 0) {
            list.innerHTML = '<div class="empty-state">暂无交易记录</div>';
            return;
        }

        const typeMap = {
            'recharge': '充值',
            'consume': '消费',
            'transfer_out': '转出',
            'transfer_in': '转入',
            'refund': '退款'
        };

        list.innerHTML = transactions.map(t => {
            const isConsume = t.type === 'consume';
            const amountClass = (t.type === 'recharge' || t.type === 'refund' || t.type === 'transfer_in') 
                ? 'amount-positive' : 'amount-negative';
            const time = new Date(t.createdAt * 1000).toLocaleString();
            const refundBtn = isConsume ? 
                `<button class="btn refund-btn btn-primary" onclick="Actions.quickRefund('${t.id}')">退款</button>` : '';
            
            return `
                <div class="transaction-item">
                    <div class="transaction-info">
                        <div class="transaction-type">${typeMap[t.type] || t.type}</div>
                        <div class="transaction-desc">${t.description}</div>
                    </div>
                    <div class="transaction-amount ${amountClass}">
                        ${t.type === 'transfer_out' || t.type === 'consume' ? '-' : '+'}${t.amount}
                    </div>
                    <div class="transaction-time">${time}</div>
                    ${refundBtn}
                </div>
            `;
        }).join('');
    },

    renderPagination(pagination) {
        const { page, pageSize, total, totalPages } = pagination;
        const paginationContainer = document.getElementById('pagination');
        
        if (totalPages <= 1) {
            paginationContainer.innerHTML = '';
            return;
        }

        let html = '';

        html += `<button class="pagination-btn" onclick="Transactions.goToPage(1)" ${page === 1 ? 'disabled' : ''}>首页</button>`;
        html += `<button class="pagination-btn" onclick="Transactions.goToPage(${page - 1})" ${page === 1 ? 'disabled' : ''}>上一页</button>`;

        const startPage = Math.max(1, page - 2);
        const endPage = Math.min(totalPages, page + 2);

        for (let i = startPage; i <= endPage; i++) {
            html += `<button class="pagination-btn ${i === page ? 'active' : ''}" onclick="Transactions.goToPage(${i})">${i}</button>`;
        }

        html += `<button class="pagination-btn" onclick="Transactions.goToPage(${page + 1})" ${page === totalPages ? 'disabled' : ''}>下一页</button>`;
        html += `<button class="pagination-btn" onclick="Transactions.goToPage(${totalPages})" ${page === totalPages ? 'disabled' : ''}>末页</button>`;
        html += `<span class="pagination-info">共 ${total} 条，第 ${page}/${totalPages} 页</span>`;

        paginationContainer.innerHTML = html;
    },

    updateActiveFilterTab(type) {
        document.querySelectorAll('.filter-tab').forEach(tab => {
            tab.classList.toggle('active', tab.dataset.type === type);
        });
    }
};
