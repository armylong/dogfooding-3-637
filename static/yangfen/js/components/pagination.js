// 分页组件
class Pagination {
    constructor(containerId, onPageChange) {
        this.container = document.getElementById(containerId);
        this.onPageChange = onPageChange;
        this.currentPage = 1;
        this.totalPages = 1;
        this.pageSize = 10;
    }

    render(page, totalPages, pageSize) {
        this.currentPage = page;
        this.totalPages = totalPages;
        this.pageSize = pageSize;

        if (totalPages <= 1) {
            this.container.innerHTML = '';
            return;
        }

        let html = '<div class="pagination">';
        
        html += `<button onclick="pagination.goToPage(1)" ${page === 1 ? 'disabled' : ''}>首页</button>`;
        html += `<button onclick="pagination.goToPage(${page - 1})" ${page === 1 ? 'disabled' : ''}>上一页</button>`;
        
        const startPage = Math.max(1, page - 2);
        const endPage = Math.min(totalPages, page + 2);
        
        for (let i = startPage; i <= endPage; i++) {
            if (i === page) {
                html += `<button class="page-info" style="background: #667eea; color: white; border-color: #667eea;">${i}</button>`;
            } else {
                html += `<button onclick="pagination.goToPage(${i})">${i}</button>`;
            }
        }
        
        html += `<button onclick="pagination.goToPage(${page + 1})" ${page === totalPages ? 'disabled' : ''}>下一页</button>`;
        html += `<button onclick="pagination.goToPage(${totalPages})" ${page === totalPages ? 'disabled' : ''}>末页</button>`;
        
        html += `<span class="page-info">第 ${page}/${totalPages} 页</span>`;
        html += '</div>';
        
        this.container.innerHTML = html;
    }

    goToPage(page) {
        if (page < 1 || page > this.totalPages) return;
        this.onPageChange(page);
    }

    reset() {
        this.currentPage = 1;
        this.totalPages = 1;
    }
}

let pagination;
