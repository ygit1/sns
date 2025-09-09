class SNSApp {
    constructor() {
        this.token = localStorage.getItem('sns_token');
        this.currentUser = null;
        this.init();
    }

    init() {
        this.checkAuth();
        this.setupEventListeners();
    }

    async checkAuth() {
        if (this.token) {
            try {
                const user = await this.fetchWithAuth('/api/profile');
                this.currentUser = user;
                this.showDashboard();
            } catch (error) {
                localStorage.removeItem('sns_token');
                this.token = null;
                this.showAuth();
            }
        } else {
            this.showAuth();
        }
    }

    setupEventListeners() {
        // Auth form listeners
        document.addEventListener('submit', (e) => {
            if (e.target.id === 'loginForm') {
                e.preventDefault();
                this.handleLogin(e.target);
            } else if (e.target.id === 'registerForm') {
                e.preventDefault();
                this.handleRegister(e.target);
            } else if (e.target.id === 'postForm') {
                e.preventDefault();
                this.handleCreatePost(e.target);
            }
        });

        // Tab switching
        document.addEventListener('click', (e) => {
            if (e.target.classList.contains('auth-tab')) {
                this.switchAuthTab(e.target);
            } else if (e.target.classList.contains('logout-btn')) {
                this.handleLogout();
            } else if (e.target.classList.contains('like-btn')) {
                this.handleLike(e.target);
            } else if (e.target.classList.contains('load-more-btn')) {
                this.loadMorePosts();
            }
        });
    }

    showAuth() {
        document.body.innerHTML = `
            <div class="auth-container">
                <div class="auth-card">
                    <div class="auth-header">
                        <h1 class="auth-title">Advanced SNS</h1>
                        <p class="auth-subtitle">Connect with friends and share your thoughts</p>
                    </div>

                    <div class="auth-tabs">
                        <button class="auth-tab active" data-tab="login">Sign In</button>
                        <button class="auth-tab" data-tab="register">Sign Up</button>
                    </div>

                    <div id="authMessage"></div>

                    <!-- Login Form -->
                    <form id="loginForm" class="auth-form">
                        <div class="form-group">
                            <label class="form-label">Username or Email</label>
                            <input type="text" name="identifier" class="form-input" required>
                        </div>
                        <div class="form-group">
                            <label class="form-label">Password</label>
                            <input type="password" name="password" class="form-input" required>
                        </div>
                        <button type="submit" class="btn btn-primary btn-full">Sign In</button>
                    </form>

                    <!-- Register Form -->
                    <form id="registerForm" class="auth-form hidden">
                        <div class="form-group">
                            <label class="form-label">Username</label>
                            <input type="text" name="username" class="form-input" required minlength="3" maxlength="20">
                        </div>
                        <div class="form-group">
                            <label class="form-label">Email</label>
                            <input type="email" name="email" class="form-input" required>
                        </div>
                        <div class="form-group">
                            <label class="form-label">Password</label>
                            <input type="password" name="password" class="form-input" required minlength="6">
                        </div>
                        <div class="form-group">
                            <label class="form-label">Bio (Optional)</label>
                            <textarea name="bio" class="form-input form-textarea" placeholder="Tell us about yourself..."></textarea>
                        </div>
                        <button type="submit" class="btn btn-primary btn-full">Sign Up</button>
                    </form>
                </div>
            </div>

            <style>
                .auth-tabs {
                    display: flex;
                    margin-bottom: 30px;
                    border-bottom: 2px solid var(--border-color);
                }
                .auth-tab {
                    flex: 1;
                    padding: 12px;
                    background: none;
                    border: none;
                    font-size: 1rem;
                    font-weight: 600;
                    color: var(--text-secondary);
                    cursor: pointer;
                    border-bottom: 3px solid transparent;
                    transition: var(--transition);
                }
                .auth-tab.active {
                    color: var(--primary-color);
                    border-bottom-color: var(--primary-color);
                }
                .auth-tab:hover:not(.active) {
                    color: var(--text-primary);
                }
            </style>
        `;
    }

    showDashboard() {
        document.body.innerHTML = `
            <!-- Navigation -->
            <nav class="navbar">
                <div class="container navbar-content">
                    <a href="#" class="navbar-brand">Advanced SNS</a>
                    <div class="navbar-nav">
                        <span class="nav-link">@${this.currentUser.username}</span>
                        <button class="btn btn-sm btn-secondary logout-btn">Logout</button>
                    </div>
                </div>
            </nav>

            <!-- Main Content -->
            <div class="container">
                <div class="main-content">
                    <!-- Left Sidebar -->
                    <div class="sidebar">
                        <div class="user-profile">
                            <div class="post-avatar">${this.currentUser.username[0].toUpperCase()}</div>
                            <h3>${this.currentUser.username}</h3>
                            <p class="text-muted">${this.currentUser.bio || 'No bio yet'}</p>
                        </div>
                        
                        <div style="margin-top: 20px;">
                            <h4>Trending</h4>
                            <div id="trendingHashtags"></div>
                        </div>
                    </div>

                    <!-- Main Feed -->
                    <div class="feed">
                        <!-- Post Form -->
                        <form id="postForm" class="post-form">
                            <div class="form-group">
                                <textarea name="content" class="form-input form-textarea" 
                                    placeholder="What's happening?" maxlength="500" required></textarea>
                            </div>
                            <div class="form-group">
                                <input type="url" name="image_url" class="form-input" 
                                    placeholder="Image URL (optional)">
                            </div>
                            <button type="submit" class="btn btn-primary">Tweet</button>
                        </form>

                        <!-- Posts -->
                        <div id="postsContainer"></div>
                        
                        <div class="text-center mt-20">
                            <button class="btn btn-secondary load-more-btn">Load More</button>
                        </div>
                    </div>

                    <!-- Right Sidebar -->
                    <div class="sidebar">
                        <h4>Who to follow</h4>
                        <div id="suggestedUsers"></div>
                        
                        <div style="margin-top: 20px;">
                            <h4>Notifications</h4>
                            <div id="notifications"></div>
                        </div>
                    </div>
                </div>
            </div>
        `;

        this.loadTimeline();
        this.loadTrendingHashtags();
        this.loadNotifications();
    }

    switchAuthTab(tab) {
        const tabs = document.querySelectorAll('.auth-tab');
        const forms = document.querySelectorAll('.auth-form');
        
        tabs.forEach(t => t.classList.remove('active'));
        forms.forEach(f => f.classList.add('hidden'));
        
        tab.classList.add('active');
        const targetForm = tab.dataset.tab === 'login' ? 'loginForm' : 'registerForm';
        document.getElementById(targetForm).classList.remove('hidden');
    }

    async handleLogin(form) {
        const formData = new FormData(form);
        const data = {
            password: formData.get('password')
        };
        
        const identifier = formData.get('identifier');
        if (identifier.includes('@')) {
            data.email = identifier;
        } else {
            data.username = identifier;
        }

        try {
            const result = await this.apiCall('/api/auth/login', 'POST', data);
            this.token = result.token;
            this.currentUser = result.user;
            localStorage.setItem('sns_token', this.token);
            this.showDashboard();
        } catch (error) {
            this.showMessage(error.message || 'Login failed', 'error');
        }
    }

    async handleRegister(form) {
        const formData = new FormData(form);
        const data = {
            username: formData.get('username'),
            email: formData.get('email'),
            password: formData.get('password'),
            bio: formData.get('bio')
        };

        try {
            const result = await this.apiCall('/api/auth/register', 'POST', data);
            this.token = result.token;
            this.currentUser = result.user;
            localStorage.setItem('sns_token', this.token);
            this.showDashboard();
        } catch (error) {
            this.showMessage(error.message || 'Registration failed', 'error');
        }
    }

    handleLogout() {
        localStorage.removeItem('sns_token');
        this.token = null;
        this.currentUser = null;
        this.showAuth();
    }

    async handleCreatePost(form) {
        const formData = new FormData(form);
        const data = {
            content: formData.get('content'),
            image_url: formData.get('image_url')
        };

        try {
            await this.fetchWithAuth('/api/posts', 'POST', data);
            form.reset();
            this.loadTimeline();
            this.showMessage('Post created successfully!', 'success');
        } catch (error) {
            this.showMessage(error.message || 'Failed to create post', 'error');
        }
    }

    async loadTimeline(offset = 0) {
        try {
            const posts = await this.fetchWithAuth(\`/api/timeline?limit=10&offset=\${offset}\`);
            const container = document.getElementById('postsContainer');
            
            if (offset === 0) {
                container.innerHTML = '';
            }
            
            posts.forEach(post => {
                container.appendChild(this.createPostElement(post));
            });
        } catch (error) {
            console.error('Failed to load timeline:', error);
        }
    }

    async loadTrendingHashtags() {
        try {
            const hashtags = await this.apiCall('/api/hashtags/trending?limit=5');
            const container = document.getElementById('trendingHashtags');
            
            container.innerHTML = hashtags.map(tag => 
                \`<div style="padding: 8px 0; border-bottom: 1px solid var(--border-color);">
                    <strong>#\${tag.name}</strong>
                    <div class="text-muted">\${tag.count} posts</div>
                </div>\`
            ).join('');
        } catch (error) {
            console.error('Failed to load trending hashtags:', error);
        }
    }

    async loadNotifications() {
        try {
            const result = await this.fetchWithAuth('/api/notifications?limit=5');
            const container = document.getElementById('notifications');
            
            container.innerHTML = result.notifications.map(notification => 
                \`<div style="padding: 8px 0; border-bottom: 1px solid var(--border-color); \${notification.is_read ? '' : 'font-weight: bold;'}">
                    <div style="font-size: 0.9rem;">\${notification.message}</div>
                    <div class="text-muted" style="font-size: 0.8rem;">\${this.formatDate(notification.created_at)}</div>
                </div>\`
            ).join('');
        } catch (error) {
            console.error('Failed to load notifications:', error);
        }
    }

    createPostElement(post) {
        const div = document.createElement('div');
        div.className = 'post';
        div.innerHTML = \`
            <div class="post-header">
                <div class="post-avatar">\${post.username ? post.username[0].toUpperCase() : 'U'}</div>
                <div>
                    <span class="post-user">\${post.username || 'Unknown User'}</span>
                    <span class="post-username">@\${post.username || 'unknown'}</span>
                </div>
                <span class="post-time">\${this.formatDate(post.created_at)}</span>
            </div>
            <div class="post-content">\${this.formatContent(post.content)}</div>
            \${post.image_url ? \`<img src="\${post.image_url}" style="max-width: 100%; border-radius: var(--border-radius); margin-bottom: 15px;">\` : ''}
            <div class="post-actions">
                <button class="post-action like-btn" data-post-id="\${post.id}">
                    ❤️ \${post.like_count || 0}
                </button>
                <button class="post-action">
                    💬 Reply
                </button>
                <button class="post-action">
                    🔄 Share
                </button>
            </div>
        \`;
        return div;
    }

    formatContent(content) {
        return content
            .replace(/#(\\w+)/g, '<span style="color: var(--primary-color); font-weight: 600;">#$1</span>')
            .replace(/@(\\w+)/g, '<span style="color: var(--primary-color); font-weight: 600;">@$1</span>');
    }

    formatDate(dateString) {
        const date = new Date(dateString);
        const now = new Date();
        const diff = now - date;
        
        if (diff < 60000) return 'just now';
        if (diff < 3600000) return Math.floor(diff / 60000) + 'm';
        if (diff < 86400000) return Math.floor(diff / 3600000) + 'h';
        return Math.floor(diff / 86400000) + 'd';
    }

    async handleLike(button) {
        const postId = button.dataset.postId;
        try {
            await this.fetchWithAuth(\`/api/posts/\${postId}/like\`, 'POST');
            // Reload timeline to update like counts
            this.loadTimeline();
        } catch (error) {
            console.error('Failed to like post:', error);
        }
    }

    loadMorePosts() {
        const posts = document.querySelectorAll('.post');
        this.loadTimeline(posts.length);
    }

    showMessage(message, type = 'info') {
        const messageDiv = document.getElementById('authMessage');
        if (messageDiv) {
            messageDiv.innerHTML = \`<div class="alert alert-\${type}">\${message}</div>\`;
            setTimeout(() => {
                messageDiv.innerHTML = '';
            }, 5000);
        }
    }

    async apiCall(endpoint, method = 'GET', data = null) {
        const options = {
            method,
            headers: {
                'Content-Type': 'application/json',
            }
        };

        if (data) {
            options.body = JSON.stringify(data);
        }

        const response = await fetch(endpoint, options);
        const result = await response.json();

        if (!response.ok) {
            throw new Error(result.error || 'Request failed');
        }

        return result;
    }

    async fetchWithAuth(endpoint, method = 'GET', data = null) {
        const options = {
            method,
            headers: {
                'Content-Type': 'application/json',
                'Authorization': \`Bearer \${this.token}\`
            }
        };

        if (data) {
            options.body = JSON.stringify(data);
        }

        const response = await fetch(endpoint, options);
        const result = await response.json();

        if (!response.ok) {
            if (response.status === 401) {
                this.handleLogout();
                return;
            }
            throw new Error(result.error || 'Request failed');
        }

        return result;
    }
}

// Initialize the app when the page loads
document.addEventListener('DOMContentLoaded', () => {
    new SNSApp();
});