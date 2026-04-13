/**
 * UI模块
 * 处理界面渲染和DOM操作
 */

// 交易类型映射
const TYPE_MAP = {
    'recharge': '充值',
    'consume': '消费',
    'transfer_out': '转出',
    'transfer_in': '转入',
    'refund': '退款'
};

// 交易类型筛选选项
const FILTER_OPTIONS = [
    { key: '', label: '全部' },
    { key: 'recharge', label: '充值' },
    { key: 'consume', label: '消费' },
    { key: 'transfer_out,transfer_in', label: '转账' },
    { key: 'refund', label: '退款' }
];

/**
 * 显示结果信息
 * @param {Object} data - 要显示的数据
 * @param {boolean} isError - 是否为错误信息
 */
export function showResult(data, isError = false) {
    const panel = document.getElementById('resultPanel');
    if (!panel) return;
    
    panel.style.display = 'block';
    panel.className = 'result-panel ' + (isError ? 'result-error' : 'result-success');
    panel.textContent = JSON.stringify(data, null, 2);
}

/**
 * 更新余额显示
 * @param {number} balance - 余额
 */
export function updateBalanceDisplay(balance) {
    const element = document.getElementById('currentBalance');
    if (element) {
        element.textContent = balance;
    }
}

/**
 * 更新UID显示
 * @param {string} uid - 用户ID
 */
export function updateUidDisplay(uid) {
    const element = document.getElementById('uidDisplay');
    if (element) {
        element.textContent = uid;
    }
}

/**
 * 隐藏UID模态框
 */
export function hideUidModal() {
    const modal = document.getElementById('uidModal');
    if (modal) {
        modal.classList.add('hidden');
    }
}

/**
 * 渲染筛选标签
 * @param {string} currentFilter - 当前筛选条件
 * @param {Function} onFilterChange - 筛选变化回调
 */
export function renderFilterTabs(currentFilter, onFilterChange) {
    const container = document.getElementById('filterTabs');
    if (!container) return;

    container.innerHTML = FILTER_OPTIONS.map(option => `
        <button class="filter-tab ${option.key === currentFilter ? 'active' : ''}" 
                data-type="${option.key}">
            ${option.label}
        </button>
    `).join('');

    // 绑定点击事件
    container.querySelectorAll('.filter-tab').forEach(tab => {
        tab.addEventListener('click', () => {
            const type = tab.dataset.type;
            onFilterChange(type);
        });
    });
}

/**
 * 渲染交易记录列表
 * @param {Array} transactions - 交易记录数组
 * @param {Function} onRefund - 退款回调
 */
export function renderTransactionList(transactions, onRefund) {
    const container = document.getElementById('transactionList');
    if (!container) return;

    if (!transactions || transactions.length === 0) {
        container.innerHTML = '<div class="empty-state">暂无交易记录</div>';
        return;
    }

    container.innerHTML = transactions.map(t => {
        const isConsume = t.type === 'consume';
        const isNegative = t.type === 'transfer_out' || t.type === 'consume';
        const amountClass = isNegative ? 'amount-negative' : 'amount-positive';
        const sign = isNegative ? '-' : '+';
        const time = new Date(t.createdAt * 1000).toLocaleString();
        const refundBtn = isConsume ? 
            `<button class="btn btn-primary btn-small refund-btn" data-id="${t.id}">退款</button>` : '';
        
        return `
            <div class="transaction-item">
                <div class="transaction-info">
                    <div class="transaction-type">${TYPE_MAP[t.type] || t.type}</div>
                    <div class="transaction-desc">${t.description}</div>
                </div>
                <div class="transaction-amount ${amountClass}">
                    ${sign}${t.amount}
                </div>
                <div class="transaction-time">${time}</div>
                ${refundBtn}
            </div>
        `;
    }).join('');

    // 绑定退款按钮事件
    container.querySelectorAll('.refund-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const id = btn.dataset.id;
            onRefund(id);
        });
    });
}

/**
 * 渲染分页控件
 * @param {Object} pagination - 分页信息
 * @param {Function} onPageChange - 页码变化回调
 */
export function renderPagination(pagination, onPageChange) {
    const { page, pageSize, total, totalPages } = pagination;
    const container = document.getElementById('pagination');
    if (!container) return;

    if (totalPages <= 1) {
        container.innerHTML = '';
        return;
    }

    let html = `
        <button class="pagination-btn" ${page <= 1 ? 'disabled' : ''} data-page="${page - 1}">
            上一页
        </button>
        <span class="pagination-info">${page} / ${totalPages} 页 (共 ${total} 条)</span>
        <button class="pagination-btn" ${page >= totalPages ? 'disabled' : ''} data-page="${page + 1}">
            下一页
        </button>
    `;

    // 添加页码快捷按钮
    const pageButtons = [];
    const startPage = Math.max(1, page - 2);
    const endPage = Math.min(totalPages, page + 2);

    for (let i = startPage; i <= endPage; i++) {
        pageButtons.push(`
            <button class="pagination-btn ${i === page ? 'active' : ''}" data-page="${i}">
                ${i}
            </button>
        `);
    }

    if (pageButtons.length > 0) {
        html += '<div style="margin-left: 15px;">' + pageButtons.join('') + '</div>';
    }

    container.innerHTML = html;

    // 绑定点击事件
    container.querySelectorAll('.pagination-btn[data-page]').forEach(btn => {
        btn.addEventListener('click', () => {
            const newPage = parseInt(btn.dataset.page);
            if (newPage >= 1 && newPage <= totalPages && newPage !== page) {
                onPageChange(newPage);
            }
        });
    });
}

/**
 * 获取表单输入值
 * @param {string} id - 输入框ID
 * @returns {string} 输入值
 */
export function getInputValue(id) {
    const element = document.getElementById(id);
    return element ? element.value.trim() : '';
}

/**
 * 获取数字输入值
 * @param {string} id - 输入框ID
 * @returns {number} 数字值
 */
export function getNumberInputValue(id) {
    const value = getInputValue(id);
    return parseInt(value) || 0;
}

/**
 * 清空输入框
 * @param {string} id - 输入框ID
 */
export function clearInput(id) {
    const element = document.getElementById(id);
    if (element) {
        element.value = '';
    }
}

/**
 * 显示确认对话框
 * @param {string} message - 确认消息
 * @returns {boolean} 是否确认
 */
export function confirm(message) {
    return window.confirm(message);
}

/**
 * 显示警告
 * @param {string} message - 警告消息
 */
export function alert(message) {
    window.alert(message);
}
