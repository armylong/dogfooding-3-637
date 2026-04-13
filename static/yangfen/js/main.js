/**
 * 氧分系统主入口文件
 * 初始化应用并绑定事件
 */

import * as ui from './modules/ui.js';
import * as actions from './modules/actions.js';

// 全局应用状态
window.appState = {
    currentUid: '',
    currentPage: 1,
    pageSize: 10,
    currentFilter: '',
    orderBy: 'created_at',
    order: 'desc',
    totalPages: 1
};

/**
 * 初始化应用
 */
function initApp() {
    // 绑定UID模态框确认按钮
    const confirmBtn = document.getElementById('confirmUidBtn');
    if (confirmBtn) {
        confirmBtn.addEventListener('click', () => {
            const uid = document.getElementById('modalUidInput').value.trim();
            actions.handleUidConfirm(uid);
        });
    }

    // 绑定回车键确认UID
    const uidInput = document.getElementById('modalUidInput');
    if (uidInput) {
        uidInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                const uid = uidInput.value.trim();
                actions.handleUidConfirm(uid);
            }
        });
    }

    // 绑定充值按钮
    const rechargeBtn = document.getElementById('rechargeBtn');
    if (rechargeBtn) {
        rechargeBtn.addEventListener('click', actions.handleRecharge);
    }

    // 绑定快速充值按钮
    document.querySelectorAll('.quick-recharge-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const amount = parseInt(btn.dataset.amount);
            actions.quickRecharge(amount);
        });
    });

    // 绑定消费按钮
    const consumeBtn = document.getElementById('consumeBtn');
    if (consumeBtn) {
        consumeBtn.addEventListener('click', actions.handleConsume);
    }

    // 绑定快速消费按钮
    document.querySelectorAll('.quick-consume-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const amount = parseInt(btn.dataset.amount);
            actions.quickConsume(amount);
        });
    });

    // 绑定转账按钮
    const transferBtn = document.getElementById('transferBtn');
    if (transferBtn) {
        transferBtn.addEventListener('click', actions.handleTransfer);
    }

    // 绑定退款按钮
    const refundBtn = document.getElementById('refundBtn');
    if (refundBtn) {
        refundBtn.addEventListener('click', () => actions.handleRefund());
    }

    // 绑定清除数据按钮
    const clearBtn = document.getElementById('clearDataBtn');
    if (clearBtn) {
        clearBtn.addEventListener('click', actions.handleClearData);
    }

    // 绑定排序控件
    const orderBySelect = document.getElementById('orderBy');
    const orderSelect = document.getElementById('order');
    
    if (orderBySelect) {
        orderBySelect.addEventListener('change', () => {
            actions.handleSortChange(orderBySelect.value, orderSelect?.value || 'desc');
        });
    }
    
    if (orderSelect) {
        orderSelect.addEventListener('change', () => {
            actions.handleSortChange(orderBySelect?.value || 'created_at', orderSelect.value);
        });
    }

    // 初始化筛选标签
    ui.renderFilterTabs('', actions.handleFilterChange);

    // 聚焦到UID输入框
    if (uidInput) {
        uidInput.focus();
    }
}

// DOM加载完成后初始化
document.addEventListener('DOMContentLoaded', initApp);

// 导出全局函数供HTML内联事件使用
window.confirmUid = () => {
    const uid = document.getElementById('modalUidInput').value.trim();
    actions.handleUidConfirm(uid);
};

window.recharge = actions.handleRecharge;
window.quickRecharge = actions.quickRecharge;
window.consume = actions.handleConsume;
window.quickConsume = actions.quickConsume;
window.transfer = actions.handleTransfer;
window.refund = () => actions.handleRefund();
window.quickRefund = (id) => actions.handleRefund(id);
window.clearData = actions.handleClearData;
