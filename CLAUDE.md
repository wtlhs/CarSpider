# CarSpider 项目规则

## 核心规则 - 必须遵守

### 🚫 禁止删除已采集数据

**每次启动爬虫时，绝对不允许删除之前的采集文件。**

- 必须使用 `-resume` 参数启动爬虫
- 必须使用 `-overwrite=false` 或不指定 `-overwrite` 参数
- 禁止使用 `rm -rf` 或类似命令清理 output 目录
- 禁止在代码中调用任何清空数据的函数

#### 正确的启动方式

```bash
# ✅ 正确 - 保留已有数据
go run ./cmd/carspider -class-ids=21,22,23 -output=./output -resume

# ❌ 错误 - 会删除数据
go run ./cmd/carspider -class-ids=21,22,23 -output=./output -overwrite=true
```

#### 验证数据保留

启动爬虫前，必须确认：
1. `output/` 目录存在
2. 目录中包含之前的采集数据
3. 使用 `ls output/` 检查数据完整性

## 项目配置

### 分类信息

| 分类ID | 名称 |
|--------|------|
| 21 | 行业 |
| 22 | 车企 |
| 23 | 供应链 |
| 25 | 销量 |
| 26 | 新能源 |
| 27 | 智能网联 |
| 28 | 新技术 |
| 32 | 国际 |

配置文件位置: `internal/config/classes.go`

### 日期范围设置

- 默认采集从 2026-01-01 至今的数据
- 使用 `-cutoff-date` 参数指定截止日期
- 格式: `YYYY-MM-DD` (例如: `2026-01-01`)

## 运行参数说明

```bash
go run ./cmd/carspider [参数]

必需参数:
  -class-ids     分类ID列表，逗号分隔 (默认: 21,22,23,25,26,27,28,32)
  -output        输出目录 (默认: ./output)

可选参数:
  -resume        跳过已存在文章，继续采集 [强烈推荐]
  -overwrite     覆盖已存在文件 [禁止使用]
  -cutoff-date   截止日期 (格式: YYYY-MM-DD)
  -log-level     日志级别 (DEBUG/INFO/WARN/ERROR)
  -max-concurrent 最大并发数 (默认: 5)
  -timeout       HTTP请求超时 (默认: 30s)
```

## 数据结构

### 输出目录结构

```
output/
├── 2026-01-01/
│   ├── 文章标题1.txt
│   ├── 文章标题2.txt
│   └── ...
├── 2026-01-02/
└── ...
```

### 文章文件格式

```
文章标题

文章内容...

---
URL: https://m.gasgoo.com/news/xxxxx.html
ClassID: 23
PublishTime: 2026-01-01 12:00:00
```

## 封禁检测与停止条件

### 立即停止爬虫的情况

出现以下任一情况，立即停止爬虫并报告：

1. **HTTP 状态码异常**
   - 连续出现 403 Forbidden
   - 连续出现 429 Too Many Requests
   - IP被封禁迹象

2. **连接异常**
   - 连续超时 (timeout)
   - DNS解析失败
   - 连接被重置 (connection reset)

3. **错误率过高**
   - 错误率超过 10%
   - 单页失败率超过 50%

### 错误处理原则

- 遇到封禁迹象，**立即停止**，不再重试
- 不要频繁重启爬虫
- 发现异常后等待用户指示

## 测试模式

测试配置（仅采集2页）：
```bash
go run ./cmd/test
```

测试输出目录: `./test_output/`

## 开发规范

### 代码修改

1. 修改爬虫逻辑前，必须先在测试模式验证
2. 任何影响数据存储的修改需要备份
3. 保持分类名称映射 (`classes.go`) 更新

### 提交代码

使用规范的提交信息格式：
```
feat: 添加新功能
fix: 修复问题
docs: 更新文档
```
