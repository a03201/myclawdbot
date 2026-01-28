# 🎉 Web界面改进 - 自动重连和退出功能

## ✨ 新增功能

### 1️⃣ **自动保存配对码**
- 配对成功后自动保存到浏览器localStorage
- 下次打开页面自动使用保存的配对码
- 无需重复输入，长期连接同一个bot

### 2️⃣ **断开连接按钮**
- 配对成功后在右上角显示"断开连接"按钮
- 点击后：
  - 清除保存的配对码
  - 关闭WebSocket连接
  - 返回配对界面
  - 可以输入其他bot的配对码

## 📋 使用流程

### 第一次连接
```
1. 打开 http://localhost:8081
2. 输入8位配对码（例如：46681380）
3. 点击"连接"按钮
4. 配对成功后自动保存配对码 ✓
5. 右上角显示"断开连接"按钮
```

### 下次打开
```
1. 打开 http://localhost:8081
2. 自动填充保存的配对码
3. 自动连接（0.5秒延迟）
4. 直接进入聊天界面 ✓
```

### 切换Bot
```
1. 点击右上角"断开连接"按钮
2. 清除保存的配对码
3. 输入新的bot配对码
4. 连接新的bot
```

## 🔧 技术实现

### 使用的API
- **localStorage** - 保存配对码
  - 保存：`localStorage.setItem('clawdbot_auth_code', code)`
  - 读取：`localStorage.getItem('clawdbot_auth_code')`
  - 清除：`localStorage.removeItem('clawdbot_auth_code')`

### 关键代码位置

#### 1. 保存配对码
```javascript
// 配对成功时保存（第430-433行）
if (msg.status === 'paired') {
    // ...
    if (codeInput.value && !savedCode) {
        saveAuthCode(codeInput.value);
    }
}
```

#### 2. 自动连接
```javascript
// WebSocket连接成功后（第386-394行）
savedCode = loadAuthCode();
if (savedCode) {
    console.log('Found saved auth code, auto-filling...');
    codeInput.value = savedCode;
    setTimeout(() => {
        pair();
    }, 500);
}
```

#### 3. 断开连接
```javascript
// 断开连接函数（第344-364行）
function disconnect() {
    clearAuthCode();           // 清除保存的配对码
    ws.close();                 // 关闭WebSocket
    chatScreen.classList.remove('active');
    pairScreen.classList.remove('hidden');
    logoutBtn.classList.add('hidden');
    codeInput.value = '';
    setTimeout(() => { connect(); }, 1000);  // 重新连接
}
```

## 🎨 UI改进

### 新增CSS样式（第49-72行）
```css
.header-actions {
    position: absolute;
    top: 20px;
    right: 20px;
}

.logout-btn {
    background: rgba(255, 255, 255, 0.2);
    border: 1px solid rgba(255, 255, 255, 0.3);
    color: white;
    padding: 8px 16px;
    border-radius: 6px;
    cursor: pointer;
    font-size: 14px;
}

.logout-btn:hover {
    background: rgba(255, 255, 255, 0.3);
}

.logout-btn.hidden {
    display: none;
}
```

### 新增HTML元素（第258-260行）
```html
<div class="header-actions">
    <button class="logout-btn hidden" id="logoutBtn">断开连接</button>
</div>
```

## 📊 浏览器兼容性

localStorage支持情况：
- ✅ Chrome 4+
- ✅ Firefox 3.5+
- ✅ Safari 4+
- ✅ Edge (所有版本)
- ✅ Opera 10.5+
- ❌ IE 7及以下（不支持）

## 🔒 隐私和安全

### 数据存储位置
- **localStorage** - 保存在用户浏览器中
- **不上传到服务器** - 只在本地保存
- **清除方式**：
  1. 点击"断开连接"按钮
  2. 清除浏览器缓存
  3. 无痕/隐私浏览模式

### 存储内容
```javascript
// 只保存配对码
{
    "clawdbot_auth_code": "46681380"
}
```

## 🎯 使用场景

### 场景1：长期使用同一个Bot
```
✅ 第一次输入配对码
✅ 之后每次打开自动连接
✅ 无需重复操作
```

### 场景2：测试多个Bot
```
✅ 断开当前Bot
✅ 输入新Bot配对码
✅ 自动保存新的配对码
```

### 场景3：公共电脑
```
⚠️  建议每次手动断开
⚠️  或使用无痕模式
```

## 🚀 测试方法

### 测试自动重连
```bash
1. 访问 http://localhost:8081
2. 输入配对码并连接
3. 关闭浏览器标签
4. 重新打开 http://localhost:8081
5. 观察是否自动连接 ✓
```

### 测试断开功能
```bash
1. 确认已连接状态
2. 点击"断开连接"按钮
3. 确认返回配对界面 ✓
4. 确认配对码输入框为空 ✓
5. 刷新页面，确认不会自动连接 ✓
```

### 检查localStorage
```javascript
// 浏览器控制台执行
localStorage.getItem('clawdbot_auth_code')
// 应显示当前保存的配对码或null
```

## 📝 修改文件

- **文件**：`web/index.html`
- **修改行数**：新增约50行
- **主要改动**：
  1. 新增localStorage操作函数（3个函数）
  2. 新增disconnect函数
  3. 新增logout-btn按钮和样式
  4. 修改配对成功逻辑（保存配对码）
  5. 修改连接逻辑（自动重连）

## 🎓 代码片段

### 完整的localStorage操作
```javascript
const STORAGE_KEY = 'clawdbot_auth_code';

// 保存
function saveAuthCode(code) {
    localStorage.setItem(STORAGE_KEY, code);
}

// 读取
function loadAuthCode() {
    return localStorage.getItem(STORAGE_KEY);
}

// 清除
function clearAuthCode() {
    localStorage.removeItem(STORAGE_KEY);
}
```

## ✅ 总结

这些改进使得Web界面更加**用户友好**：
- ✅ 减少重复输入
- ✅ 方便长期使用
- ✅ 灵活切换bot
- ✅ 代码简洁（约50行）

**完全符合你的需求**：长期运行一个bot时，只需要输入一次配对码，之后每次打开都会自动连接！
