const State = {
    currentUid: '',
    filterType: '',
    currentPage: 1,
    pageSize: 10,
    orderBy: 'createdAt',
    order: 'desc',

    getCurrentUid() {
        return this.currentUid;
    },

    setCurrentUid(uid) {
        this.currentUid = uid;
        document.getElementById('uidDisplay').textContent = uid;
    },

    getFilterType() {
        return this.filterType;
    },

    setFilterType(type) {
        this.filterType = type;
        this.currentPage = 1;
    },

    getCurrentPage() {
        return this.currentPage;
    },

    setCurrentPage(page) {
        this.currentPage = page;
    },

    getPageSize() {
        return this.pageSize;
    },

    getOrderBy() {
        return this.orderBy;
    },

    setOrderBy(orderBy) {
        this.orderBy = orderBy;
    },

    getOrder() {
        return this.order;
    },

    setOrder(order) {
        this.order = order;
    },

    getQueryParams() {
        return {
            type: this.filterType,
            page: this.currentPage,
            pageSize: this.pageSize,
            orderBy: this.orderBy,
            order: this.order
        };
    }
};
