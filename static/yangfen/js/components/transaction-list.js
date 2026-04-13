// 交易记录组件
class TransactionList {
    constructor(listContainerId, filtersContainerId) {
        this.listContainer = document.getElementById(listContainerId);
        this.filtersContainer = document.getElementById(filtersContainerId);
        this.currentType = '';
        this.orderBy = 'createdAt';
        this.order = 'desc';
        this.page = 1;
        this.pageSize = 10;
        this.onRefund = null;
    }

    init() {
        this.renderFilters();
    }

    renderFilters() {
        const types = [
            { key: '', label: '全部' },
            { key: 'recharge', label: '充值' },
            { key: 'consume', label: '消费' },
            { key: 'transfer_out', label: '转出' },
            { key: 'transfer_in', label: '转入' },
            { key: 'refund', label: '退款' }
        ];

        let html = '<div class="transaction-filters">';
        
        html += '<div class="filter-tabs">';
        types.forEach(type => {
            const activeClass = this.currentType === type.key ? 'active' : '';
            html += `<button class="filter-tab ${activeClass}" onclick="transactionList.filterByType('${type.key}')">${type.label}</button>`;
        });
        html += '</div>';
        
        html += '<div class="sort-controls">';
        html += '<label>排序:</label>';
        html += `<select onchange="transactionList.changeSort(this.value)">`;
        html += `<option value="createdAt-desc" ${this.orderBy === 'createdAt' && this.order === 'desc' ? 'selected' : ''}>时间倒序</option>`;
        html += `<option value="createdAt-asc" ${this.orderBy === 'createdAt' && this.order === 'asc' ? 'selected' : ''}>时间正序</option>`;
        html += `<option value="amount-desc" ${this.orderBy === 'amount' && this.order === 'desc' ? 'selected' : ''}>金额从高到低</option>`;
        html += `<option value="amount-asc" ${this.orderBy === 'amount' && this.order === 'asc' ? 'selected' : ''}>金额从低到高</option>`;
        html += '</select>';
        html += '</div>';
        
        html += '</div>';
        
        this.filtersContainer.innerHTML = html;
    }

    async loadTransactions() {
        const params = {
            type: this.currentType,
            page: this.page,
            pageSize: this.pageSize,
            orderBy: this.orderBy,
            order: this.order
        };

        const result = await api.getTransactionsWithPage(params);
        
        if (result && result.responseData) {
            this.render(result.responseData);
            return result.responseData;
        }
        
        return null;
    }

    render(data) {
        const { list, total, page, pageSize, totalPages } = data;
        
        if (!list || list.length === 0) {
            this.listContainer.innerHTML = '<div class="empty-state">暂无交易记录</div>';
            pagination.render(1, 1, 10);
            return;
        }

        const typeMap = {
            'recharge': '充值',
            'consume': '消费',
            'transfer_out': '转出',
            'transfer_in': '转入',
            'refund': '退款'
        };

        let html = '';
        list.forEach(t => {
            const isConsume = t.type === 'consume';
            const amountClass = (t.type === 'recharge' || t.type === 'refund' || t.type === 'transfer_in') ? 'amount-positive' : 'amount-negative';
            const typeClass = `type-${t.type}`;
            const time = new Date(t.createdAt * 1000).toLocaleString();
            const refundBtn = isConsume ? 
                `<button class="btn refund-btn btn-primary" onclick="transactionList.handleRefund('${t.id}')">退款</button>` : '';
            
            html += `
                <div class="transaction-item">
                    <div class="transaction-info">
                        <span class="transaction-type ${typeClass}">${typeMap[t.type] || t.type}</span>
                        <span class="transaction-desc">${t.description}</span>
                    </div>
                    <div class="transaction-amount ${amountClass}">
                        ${t.type === 'transfer_out' || t.type === 'consume' ? '-' : '+'}${t.amount}
                    </div>
                    <div class="transaction-right">
                        <span class="transaction-time">${time}</span>
                        <div class="transaction-actions">${refundBtn}</div>
                    </div>
                </div>
            `;
        });

        this.listContainer.innerHTML = html;
        pagination.render(page, totalPages, pageSize);
    }

    filterByType(type) {
        this.currentType = type;
        this.page = 1;
        this.renderFilters();
        this.loadTransactions();
    }

    changeSort(value) {
        const [orderBy, order] = value.split('-');
        this.orderBy = orderBy;
        this.order = order;
        this.page = 1;
        this.loadTransactions();
    }

    goToPage(page) {
        this.page = page;
        this.loadTransactions();
    }

    handleRefund(transactionId) {
        if (this.onRefund) {
            this.onRefund(transactionId);
        }
    }

    setRefundHandler(handler) {
        this.onRefund = handler;
    }

    refresh() {
        this.loadTransactions();
    }
}

let transactionList;
