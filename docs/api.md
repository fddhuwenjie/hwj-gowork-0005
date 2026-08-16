# 戏曲道具修护流转服务 API 文档

## 通用约定

- 基础路径：`http://localhost:8080`
- 请求/响应体均为 JSON 格式，UTF-8 编码。
- 错误响应格式：`{"error": "错误信息"}`

## 接口列表

### 1. 登记道具

- **请求**：`POST /props`
- **请求体**：
  ```json
  {
    "name": "道具名称",
    "category": "道具分类"
  }
  ```
- **响应**：`201 Created`
  ```json
  {
    "id": "prop-1",
    "name": "道具名称",
    "category": "道具分类",
    "status": "available"
  }
  ```

### 2. 演出借用

- **请求**：`POST /borrows`
- **请求体**：
  ```json
  {
    "prop_id": "prop-1",
    "borrower": "张三"
  }
  ```
- **响应**：`201 Created`
  ```json
  {
    "id": "borrow-1",
    "prop_id": "prop-1",
    "borrower": "张三",
    "borrow_time": "2025-01-01T10:00:00Z",
    "status": "active"
  }
  ```
- 可能的错误：`409 Conflict`（道具不可用、存在未完成工单或已借用）

### 3. 归还验收

- **请求**：`POST /returns`
- **请求体**：
  ```json
  {
    "borrow_id": "borrow-1",
    "damaged": true
  }
  ```
- **响应**：`200 OK`
  - 未损坏：
    ```json
    {
      "borrow": {
        "id": "borrow-1",
        "prop_id": "prop-1",
        "borrower": "张三",
        "borrow_time": "2025-01-01T10:00:00Z",
        "return_time": "2025-01-02T10:00:00Z",
        "damaged": false,
        "status": "returned"
      }
    }
    ```
  - 损坏：额外包含 `repair_order` 字段
    ```json
    {
      "borrow": { ... },
      "repair_order": {
        "id": "repair-1",
        "prop_id": "prop-1",
        "created_time": "2025-01-02T10:00:00Z",
        "status": "pending",
        "note": "归还验收发现损坏，自动创建"
      }
    }
    ```
- 可能的错误：`409 Conflict`（重复归还）

### 4. 创建修护工单

- **请求**：`POST /repairs`
- **请求体**：
  ```json
  {
    "prop_id": "prop-1",
    "note": "例行维护"
  }
  ```
- **响应**：`201 Created`
  ```json
  {
    "id": "repair-2",
    "prop_id": "prop-1",
    "created_time": "2025-01-03T10:00:00Z",
    "status": "pending",
    "note": "例行维护"
  }
  ```
- 可能的错误：`409 Conflict`（道具借用中或已有未完成工单）

### 5. 更新修护工单状态

- **请求**：`PUT /repairs/{id}`
- **请求体**：
  ```json
  {
    "status": "in_progress"
  }
  ```
  合法值：`pending`（仅初始状态）、`in_progress`、`completed`。流转必须按 `pending -> in_progress -> completed` 顺序，不可跳跃或倒退。
- **响应**：`200 OK`
  ```json
  {
    "id": "repair-2",
    "prop_id": "prop-1",
    "created_time": "2025-01-03T10:00:00Z",
    "status": "in_progress",
    "note": "例行维护"
  }
  ```
- 可能的错误：`409 Conflict`（非法流转）

### 6. 查询当前不可用道具

- **请求**：`GET /props/unavailable`
- **响应**：`200 OK`
  ```json
  {
    "props": [
      {
        "id": "prop-2",
        "name": "凤冠",
        "category": "头面",
        "status": "under_repair"
      }
    ]
  }
  ```
  状态为 `borrowed` 或 `under_repair` 的道具均会被返回。

## 状态说明

- 道具状态（`status`）：
  - `available`：可用
  - `borrowed`：借用中
  - `under_repair`：修护中（包含待修和正在修理）
- 修护工单状态（`status`）：
  - `pending`：待处理
  - `in_progress`：修护中
  - `completed`：已完成
