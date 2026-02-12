# 测试说明

## 测试目标

采集分类ID为23的文章前2页，验证爬虫功能是否正常。

## 快速测试

### Windows

双击运行 `test.bat` 或在命令行中执行：

```cmd
test.bat
```

### Linux / macOS

```bash
chmod +x test.sh
./test.sh
```

## 测试配置

- **分类ID**: 23
- **最大页数**: 2页
- **并发数**: 2
- **输出目录**: `./test_output`
- **请求速率**: 1请求/秒
- **延迟范围**: 2-5秒

## 预期结果

### 1. 成功场景

如果一切正常，你会看到类似的输出：

```
========================================
CarSpider Test Mode - 2 Pages Only
========================================
Configuration:
  Class ID: 23
  Max Pages: 2
  Output: ./test_output

Initializing HTTP client...
----------------------------------------
Fetching Page 1...
----------------------------------------
Request: isFirstPage=1, lastArticleId=0, lastIssueTime=""
Response status: 200
Page 1: Fetched 20 articles
  [1] 文章标题1
  [2] 文章标题2
  ...
[1/20] Processing: 文章标题1
  -> Fetching from: https://...
  -> Saved successfully
...
Page 1 results: Saved=20, Skipped=0, Errors=0
Waiting 3s before next page...
----------------------------------------
Fetching Page 2...
----------------------------------------
...
========================================
Test Completed!
Pages attempted: 2
Articles saved: 40
Articles skipped: 0
Errors: 0
========================================
Output directory: ./test_output
```

### 2. 输出文件

在 `test_output` 目录中，会生成多个 `.txt` 文件，每个文件包含：

```
文章标题

正文内容段落1

正文内容段落2

---
URL: https://m.gasgoo.com/...
ClassID: 23
```

## 可能遇到的问题

### 问题1: "go: command not found"

**解决方案**: 安装 Go 1.21+

- Windows: https://golang.org/dl/
- Linux: `sudo apt install golang-go` 或从官网下载
- macOS: `brew install go`

### 问题2: 网络连接失败

**症状**: `ERROR: Failed to fetch page 1: dial tcp: lookup m.gasgoo.com: no such host`

**解决方案**:
1. 检查网络连接
2. 确认能够访问 gasgoo.com
3. 如果在防火墙后，可能需要配置代理

### 问题3: API返回空数据

**症状**: `Page 1: No more articles`

**可能原因**:
1. API结构已变化
2. 需要登录/Cookie
3. IP被临时限制

**解决方案**:
1. 检查API响应的完整body
2. 使用浏览器开发者工具对比请求
3. 增加延迟时间

### 问题4: HTML解析失败

**症状**: `ERROR: Failed to extract title: title not found`

**解决方案**:
1. 用浏览器访问文章URL
2. 检查页面结构是否变化
3. 更新 `scraper.go` 中的CSS选择器

### 问题5: 速率限制/被封锁

**症状**:
- HTTP 429 (Too Many Requests)
- 连接超时
- 返回验证码页面

**解决方案**:
1. 降低并发数: `MaxConcurrent: 1`
2. 增加延迟: `MinDelay: 5s, MaxDelay: 10s`
3. 降低速率: `RequestsPerSecond: 0.2`

## 手动测试步骤

如果脚本运行有问题，可以手动执行：

```bash
# 1. 初始化模块
go mod init github.com/wtlhs/CarSpider

# 2. 添加依赖
go get golang.org/x/net/html

# 3. 整理依赖
go mod tidy

# 4. 编译测试版本
go build -o bin/test ./cmd/test

# 5. 运行测试
./bin/test  # Linux/macOS
bin\test.exe  # Windows
```

## 调试技巧

### 1. 查看完整日志

测试版本已经设置为 DEBUG 级别，会输出详细日志。

### 2. 检查API响应

日志中会显示API响应的前500字符，帮助诊断问题。

### 3. 单独测试API

使用 curl 测试API是否可访问：

```bash
curl -X POST https://m.gasgoo.com/News2021/Index.aspx/GetNewsList \
  -H "Content-Type: application/json" \
  -d '{"classid":"23","isFirstPage":1,"lastArticleId":0,"lastIssueTime":""}'
```

### 4. 检查文章页面

在浏览器中打开一个文章URL，验证：
- 页面是否可访问
- 标题是否在 `h1.detailTitle`
- 正文是否在 `div.deContent`

## 测试检查清单

- [ ] Go 环境已安装
- [ ] 依赖下载成功
- [ ] 编译成功无错误
- [ ] 能连接到 gasgoo.com
- [ ] 第1页获取成功
- [ ] 第2页获取成功
- [ ] 文章详情页抓取成功
- [ ] 文件保存到 test_output
- [ ] 文件内容格式正确
- [ ] 无错误或错误在可接受范围

## 下一步

测试成功后，可以：

1. **增加页数测试**: 修改 `maxPages` 变量
2. **测试其他分类**: 修改 `classID` 变量
3. **测试断点续传**: 设置 `Resume: true` 再次运行
4. **测试完整爬虫**: 使用 `make build && make run`

## 获取帮助

如果遇到问题，检查：
1. README.md - 完整使用说明
2. BUILD.md - 构建说明
3. 日志文件 - 错误详情
