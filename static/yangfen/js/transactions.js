const Transactions = {
    async refresh() {
        const queryParams = State.getQueryParams();
        const result = await API.getTransactions(queryParams);
        
        if (result) {
            UI.renderTransactionList(result.list);
            UI.renderPagination({
                page: result.page,
                pageSize: result.pageSize,
                total: result.total,
                totalPages: result.totalPages
            });
        }
    },

    filterByType(type) {
        State.setFilterType(type);
        UI.updateActiveFilterTab(type);
        this.refresh();
    },

    goToPage(page) {
        State.setCurrentPage(page);
        this.refresh();
    },

    updateSort() {
        const sortSelect = document.getElementById('sortSelect');
        const [orderBy, order] = sortSelect.value.split('_');
        State.setOrderBy(orderBy);
        State.setOrder(order);
        this.refresh();
    },

    initFilters() {
        document.querySelectorAll('.filter-tab').forEach(tab => {
            tab.addEventListener('click', () => {
                this.filterByType(tab.dataset.type);
            });
        });

        document.getElementById('sortSelect').addEventListener('change', () => {
            this.updateSort();
        });
    }
};
