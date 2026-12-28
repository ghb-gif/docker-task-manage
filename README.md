# Docker Task Manager

一个基于 Go、MySQL、Docker Compose 和 Nginx 构建的任务管理 API 项目，用于学习 Go 后端开发、容器化部署和多容器服务编排。

## 一、项目介绍

Docker Task Manager 是一个简单的任务管理系统。

后端使用 Go 开发 RESTful API，使用 MySQL 保存任务数据，通过 Docker 容器运行服务，并使用 Nginx 作为反向代理入口。

## 二、技术栈

- Go：后端 API 开发
- MySQL 8.4：关系型数据库
- Docker：应用容器化
- Docker Compose：多容器编排
- Nginx：反向代理
- Git：版本管理

## 三、项目功能

- 查询任务列表
- 创建任务
- 修改任务
- 删除任务
- MySQL 数据持久化
- Nginx 反向代理
- MySQL 健康检查
- Docker Compose 多服务部署

## 四、项目结构

    docker-task-manager/
    ├── backend/
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── go.mod
    │   ├── go.sum
    │   └── main.go
    ├── nginx/
    │   └── default.conf
    ├── .gitignore
    ├── docker-compose.yml
    └── README.md

## 五、系统架构

客户端通过 Nginx 的 80 端口访问服务，Nginx 将请求转发给 Go 后端，Go 后端通过 Docker 网络连接 MySQL 数据库。

    客户端
       |
       v
    Nginx :80
       |
       v
    Go API :8080
       |
       v
    MySQL :3306

## 六、API 接口

| 请求方法 | 接口 | 功能 |
|---|---|---|
| GET | / | 服务状态 |
| GET | /healthz | 健康检查 |
| GET | /tasks | 查询任务 |
| POST | /tasks | 创建任务 |
| PUT | /tasks/:id | 修改任务 |
| DELETE | /tasks/:id | 删除任务 |

## 七、部署方式

### 1. 环境要求

- Linux
- Docker
- Docker Compose

### 2. 配置环境变量

在项目根目录创建 `.env` 文件：

    MYSQL_ROOT_PASSWORD=请设置MySQL_ROOT密码
    DB_USER=taskuser
    DB_PASSWORD=请设置数据库用户密码
    DB_NAME=task_manager

注意：实际使用时请设置自己的密码，不要将 `.env` 提交到 Git 仓库。

### 3. 启动项目

    docker compose config
    docker compose up -d

### 4. 查看容器状态

    docker compose ps

### 5. 测试接口

    curl http://localhost/
    curl http://localhost/tasks

## 八、数据持久化

MySQL 使用 Docker Volume 保存数据：

- Volume 名称：mysql-data
- 容器数据目录：/var/lib/mysql

容器重建后，原有数据库数据仍然保存在 Docker Volume 中。

## 九、项目学习收获

通过本项目实践了：

- Go RESTful API 开发
- Go 连接 MySQL
- Dockerfile 多阶段构建
- Docker 自定义网络
- Docker Volume 数据持久化
- Docker Compose 服务编排
- Nginx 反向代理
- MySQL Healthcheck
- Git 版本管理
- 使用 .env 管理环境变量
