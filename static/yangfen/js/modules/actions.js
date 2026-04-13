/**
 * Actions模块
 * 处理用户操作和业务逻辑
 */

import * as api from './api.js';
import * as ui from './ui.js';

/**
 * 刷新余额显示
 */
export async function refreshBalance() {
    try {
        const data = await api.getBalance();
        if (data.responseData) {
            ui.updateBalanceDisplay(data.responseData.balance);
        }
    } catch (error) {
        console.error('获取余额失败:', error);
    }
}

/**
 * 刷新交易记录列表
 * @param {Object} options - 查询选项
 */
export async function refreshTransactions(options = {}) {
    const state = window.appState;
    
    try {
        const queryOptions = {
            page: options.page || state.currentPage,
            pageSize: options.pageSize || state.pageSize,
            type: options.type !== undefined ? options.type : state.currentFilter,
            orderBy: options.orderBy || state.orderBy,
            order: options.order || state.order
        };

        const data = await api.getTransactionsV2(queryOptions);
        
        if (data.responseData) {
            const { list, total, page, pageSize, totalPages } = data.responseData;
            
            // 更新状态
            state.currentPage = page;
            state.totalPages = totalPages;
            
            // 渲染列表
            ui.renderTransactionList(list, handleRefund);
            
            // 渲染分页
            ui.renderPagination({ page, pageSize, total, totalPages }, (newPage) => {
                state.currentPage = newPage;
                refreshTransactions({ page: newPage });
            });
        }
    } catch (error) {
        console.error('获取交易记录失败:', error);
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 处理充值
 */
export async function handleRecharge() {
    const amount = ui.getNumberInputValue('rechargeAmount');
    if (!amount || amount <= 0) {
        ui.showResult({ error: '请输入有效的充值金额' }, true);
        return;
    }
    
    const expireSec = ui.getNumberInputValue('expireSec') || 86400;
    
    try {
        const data = await api.recharge(amount, expireSec);
        ui.showResult(data.responseData);
        ui.clearInput('rechargeAmount');
        await refreshBalance();
        await refreshTransactions();
    } catch (error) {
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 快速充值
 * @param {number} amount - 充值金额
 */
export async function quickRecharge(amount) {
    try {
        const data = await api.recharge(amount);
        ui.showResult(data.responseData);
        await refreshBalance();
        await refreshTransactions();
    } catch (error) {
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 处理消费
 */
export async function handleConsume() {
    const amount = ui.getNumberInputValue('consumeAmount');
    if (!amount || amount <= 0) {
        ui.showResult({ error: '请输入有效的消费金额' }, true);
        return;
    }
    
    try {
        const data = await api.consume(amount);
        ui.showResult(data.responseData);
        ui.clearInput('consumeAmount');
        await refreshBalance();
        await refreshTransactions();
    } catch (error) {
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 快速消费
 * @param {number} amount - 消费金额
 */
export async function quickConsume(amount) {
    try {
        const data = await api.consume(amount);
        ui.showResult(data.responseData);
        await refreshBalance();
        await refreshTransactions();
    } catch (error) {
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 处理转账
 */
export async function handleTransfer() {
    const toUid = ui.getInputValue('toUid');
    const amount = ui.getNumberInputValue('transferAmount');
    
    if (!toUid) {
        ui.showResult({ error: '请输入目标用户ID' }, true);
        return;
    }
    if (!amount || amount <= 0) {
        ui.showResult({ error: '请输入有效的转账金额' }, true);
        return;
    }
    
    try {
        const data = await api.transfer(toUid, amount);
        ui.showResult(data.responseData);
        ui.clearInput('toUid');
        ui.clearInput('transferAmount');
        await refreshBalance();
        await refreshTransactions();
    } catch (error) {
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 处理退款
 * @param {string} transactionId - 交易ID
 */
export async function handleRefund(transactionId) {
    if (!transactionId) {
        transactionId = ui.getInputValue('transactionId');
    }
    
    if (!transactionId) {
        ui.showResult({ error: '请输入交易号' }, true);
        return;
    }
    
    try {
        const data = await api.refund(transactionId);
        ui.showResult(data.responseData);
        ui.clearInput('transactionId');
        await refreshBalance();
        await refreshTransactions();
    } catch (error) {
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 处理清除数据
 */
export async function handleClearData() {
    if (!ui.confirm('确定要清除当前用户的所有数据吗？')) {
        return;
    }
    
    try {
        const data = await api.clearData();
        ui.showResult(data.responseData);
        await refreshBalance();
        await refreshTransactions();
    } catch (error) {
        ui.showResult({ error: error.message }, true);
    }
}

/**
 * 处理筛选变化
 * @param {string} type - 筛选类型
 */
export function handleFilterChange(type) {
    window.appState.currentFilter = type;
    window.appState.currentPage = 1;
    ui.renderFilterTabs(type, handleFilterChange);
    refreshTransactions();
}

/**
 * 处理排序变化
 * @param {string} orderBy - 排序字段
 * @param {string} order - 排序方向
 */
export function handleSortChange(orderBy, order) {
    window.appState.orderBy = orderBy;
    window.appState.order = order;
    refreshTransactions();
}

/**
 * 处理UID确认
 * @param {string} uid - 用户ID
 */
export async function handleUidConfirm(uid) {
    if (!uid) {
        ui.alert('请输入用户ID');
        return false;
    }
    
    window.appState.currentUid = uid;
    ui.updateUidDisplay(uid);
    ui.hideUidModal();
    
    await refreshBalance();
    await refreshTransactions();
    
    return true;
}
