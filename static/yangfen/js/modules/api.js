/**
 * API模块
 * 封装所有后端接口调用
 */

const API_BASE = 'http://localhost/yangfen';

/**
 * 发起API请求
 * @param {string} action - 接口动作
 * @param {Object} params - 请求参数
 * @returns {Promise<Object>} 响应数据
 */
async function apiCall(action, params = {}) {
    const uid = window.appState.currentUid;
    if (!uid) {
        throw new Error('请输入用户ID');
    }

    const url = `${API_BASE}/${action}?uid=${encodeURIComponent(uid)}`;
    
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ uid, ...params })
    });
    
    const data = await response.json();
    
    if (data.errorCode !== 0 && data.errorCode !== undefined) {
        throw new Error(data.errorMessage || '请求失败');
    }
    
    return data;
}

/**
 * 查询余额
 * @returns {Promise<Object>} 余额数据
 */
export async function getBalance() {
    return apiCall('getBalance');
}

/**
 * 充值
 * @param {number} amount - 充值金额
 * @param {number} expireSec - 过期时间（秒）
 * @returns {Promise<Object>} 结果
 */
export async function recharge(amount, expireSec = 86400) {
    return apiCall('recharge', { amount, expire_sec: expireSec });
}

/**
 * 消费
 * @param {number} amount - 消费金额
 * @returns {Promise<Object>} 结果
 */
export async function consume(amount) {
    return apiCall('consume', { amount });
}

/**
 * 转账
 * @param {string} toUid - 目标用户ID
 * @param {number} amount - 转账金额
 * @returns {Promise<Object>} 结果
 */
export async function transfer(toUid, amount) {
    return apiCall('transfer', { toUid, amount });
}

/**
 * 退款
 * @param {string} transactionId - 交易ID
 * @returns {Promise<Object>} 结果
 */
export async function refund(transactionId) {
    return apiCall('refund', { transactionId });
}

/**
 * 查询交易记录（旧接口，返回所有）
 * @returns {Promise<Object>} 交易记录列表
 */
export async function getTransactions() {
    return apiCall('getTransactions');
}

/**
 * 分页查询交易记录（新接口）
 * @param {Object} options - 查询选项
 * @param {number} options.page - 页码
 * @param {number} options.pageSize - 每页条数
 * @param {string} options.type - 交易类型筛选
 * @param {string} options.orderBy - 排序字段
 * @param {string} options.order - 排序方向
 * @returns {Promise<Object>} 分页交易记录
 */
export async function getTransactionsV2(options = {}) {
    const params = {};
    if (options.page) params.page = options.page;
    if (options.pageSize) params.pageSize = options.pageSize;
    if (options.type) params.type = options.type;
    if (options.orderBy) params.orderBy = options.orderBy;
    if (options.order) params.order = options.order;
    
    return apiCall('getTransactionsV2', params);
}

/**
 * 清除用户数据
 * @returns {Promise<Object>} 结果
 */
export async function clearData() {
    return apiCall('clearData');
}
