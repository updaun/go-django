// DjanGo Framework JavaScript

// API 클라이언트 클래스
class DjanGoAPI {
    constructor(baseURL = '/api/v1') {
        this.baseURL = baseURL;
    }

    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const config = {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            ...options
        };

        try {
            const response = await fetch(url, config);
            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || 'API request failed');
            }

            return data;
        } catch (error) {
            console.error('API Error:', error);
            throw error;
        }
    }

    // 사용자 관련 API 메서드들
    async getUsers() {
        return this.request('/users');
    }

    async createUser(userData) {
        return this.request('/users', {
            method: 'POST',
            body: JSON.stringify(userData)
        });
    }

    async getUser(id) {
        return this.request(`/users/${id}`);
    }

    async updateUser(id, userData) {
        return this.request(`/users/${id}`, {
            method: 'PUT',
            body: JSON.stringify(userData)
        });
    }

    async deleteUser(id) {
        return this.request(`/users/${id}`, {
            method: 'DELETE'
        });
    }
}

// 전역 API 클라이언트 인스턴스
const api = new DjanGoAPI();

// 유틸리티 함수들
const Utils = {
    // 폼 데이터를 객체로 변환
    formToObject(form) {
        const formData = new FormData(form);
        const obj = {};
        for (let [key, value] of formData.entries()) {
            obj[key] = value;
        }
        return obj;
    },

    // 알림 표시
    showAlert(message, type = 'success') {
        const alertDiv = document.createElement('div');
        alertDiv.className = `alert alert-${type}`;
        alertDiv.textContent = message;

        // 기존 알림 제거
        const existingAlert = document.querySelector('.alert');
        if (existingAlert) {
            existingAlert.remove();
        }

        // 새 알림 추가
        document.body.insertBefore(alertDiv, document.body.firstChild);

        // 3초 후 자동 제거
        setTimeout(() => {
            alertDiv.remove();
        }, 3000);
    },

    // 로딩 상태 표시
    showLoading(element, show = true) {
        if (show) {
            element.disabled = true;
            element.textContent = '처리 중...';
        } else {
            element.disabled = false;
            element.textContent = element.dataset.originalText || '확인';
        }
    },

    // 날짜 포맷팅
    formatDate(dateString) {
        const date = new Date(dateString);
        return date.toLocaleDateString('ko-KR', {
            year: 'numeric',
            month: 'long',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        });
    },

    // 이메일 유효성 검사
    isValidEmail(email) {
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        return emailRegex.test(email);
    },

    // 디바운스 함수
    debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    }
};

// DOM이 로드된 후 실행
document.addEventListener('DOMContentLoaded', function () {
    // 모든 폼에 기본 이벤트 리스너 추가
    const forms = document.querySelectorAll('form[data-api]');
    forms.forEach(form => {
        form.addEventListener('submit', handleFormSubmit);
    });

    // 삭제 버튼에 확인 다이얼로그 추가
    const deleteButtons = document.querySelectorAll('[data-confirm]');
    deleteButtons.forEach(button => {
        button.addEventListener('click', function (e) {
            const message = this.dataset.confirm || '정말 삭제하시겠습니까?';
            if (!confirm(message)) {
                e.preventDefault();
            }
        });
    });

    // 네비게이션 활성 링크 처리
    const currentPath = window.location.pathname;
    const navLinks = document.querySelectorAll('.nav-links a');
    navLinks.forEach(link => {
        if (link.getAttribute('href') === currentPath) {
            link.classList.add('active');
        }
    });
});

// 폼 제출 처리 함수
async function handleFormSubmit(e) {
    e.preventDefault();

    const form = e.target;
    const submitButton = form.querySelector('button[type="submit"]');
    const method = form.dataset.method || 'POST';
    const endpoint = form.dataset.api;

    // 원래 버튼 텍스트 저장
    if (submitButton && !submitButton.dataset.originalText) {
        submitButton.dataset.originalText = submitButton.textContent;
    }

    try {
        Utils.showLoading(submitButton, true);

        const formData = Utils.formToObject(form);

        let result;
        switch (method.toUpperCase()) {
            case 'POST':
                result = await api.request(endpoint, {
                    method: 'POST',
                    body: JSON.stringify(formData)
                });
                break;
            case 'PUT':
                result = await api.request(endpoint, {
                    method: 'PUT',
                    body: JSON.stringify(formData)
                });
                break;
            default:
                throw new Error(`Unsupported method: ${method}`);
        }

        Utils.showAlert('성공적으로 처리되었습니다.', 'success');

        // 폼 리셋
        form.reset();

        // 페이지 새로고침 (선택적)
        if (form.dataset.reload) {
            setTimeout(() => window.location.reload(), 1000);
        }

    } catch (error) {
        Utils.showAlert(error.message, 'error');
    } finally {
        Utils.showLoading(submitButton, false);
    }
}

// 사용자 목록을 동적으로 로드하는 함수
async function loadUsers() {
    const usersList = document.getElementById('users-list');
    if (!usersList) return;

    try {
        const users = await api.getUsers();

        if (users.length === 0) {
            usersList.innerHTML = '<p class="text-muted">등록된 사용자가 없습니다.</p>';
            return;
        }

        const usersHTML = users.map(user => `
            <div class="user-item card mb-2">
                <h4>${user.username}</h4>
                <p class="text-muted">${user.email}</p>
                <small>가입일: ${Utils.formatDate(user.created_at)}</small>
                <div class="mt-2">
                    <button class="btn btn-sm btn-success" onclick="editUser('${user.id}')">수정</button>
                    <button class="btn btn-sm btn-danger ml-2" onclick="deleteUser('${user.id}')" data-confirm="이 사용자를 삭제하시겠습니까?">삭제</button>
                </div>
            </div>
        `).join('');

        usersList.innerHTML = usersHTML;

    } catch (error) {
        usersList.innerHTML = `<p class="alert alert-error">사용자 목록을 불러오는데 실패했습니다: ${error.message}</p>`;
    }
}

// 사용자 삭제 함수
async function deleteUser(id) {
    if (!confirm('정말 이 사용자를 삭제하시겠습니까?')) {
        return;
    }

    try {
        await api.deleteUser(id);
        Utils.showAlert('사용자가 삭제되었습니다.', 'success');
        loadUsers(); // 목록 새로고침
    } catch (error) {
        Utils.showAlert(`삭제 실패: ${error.message}`, 'error');
    }
}

// 사용자 수정 함수 (간단한 예시)
function editUser(id) {
    // 실제로는 모달이나 별도 페이지로 이동
    const newUsername = prompt('새로운 사용자명을 입력하세요:');
    if (newUsername) {
        updateUser(id, { username: newUsername });
    }
}

// 사용자 업데이트 함수
async function updateUser(id, userData) {
    try {
        await api.updateUser(id, userData);
        Utils.showAlert('사용자 정보가 업데이트되었습니다.', 'success');
        loadUsers(); // 목록 새로고침
    } catch (error) {
        Utils.showAlert(`업데이트 실패: ${error.message}`, 'error');
    }
}

// 페이지별 초기화 함수
const PageInit = {
    home() {
        loadUsers();
    },

    users() {
        loadUsers();
    }
};

// 현재 페이지에 맞는 초기화 실행
document.addEventListener('DOMContentLoaded', function () {
    const path = window.location.pathname;

    if (path === '/' || path === '/home') {
        PageInit.home();
    } else if (path.includes('/users')) {
        PageInit.users();
    }
});