# 사용자 관리 REST API

Go와 Gin 프레임워크, GORM ORM을 사용하여 SQLite 데이터베이스에 접근하는 REST API 서버입니다.

## 기능

- 사용자 CRUD 작업 (생성, 조회, 수정, 삭제)
- GORM ORM을 사용한 SQLite 데이터베이스 연동
- RESTful API 엔드포인트
- JSON 응답 형식
- CORS 지원
- 소프트 삭제 (Soft Delete)
- 자동 타임스탬프 (created_at, updated_at)

## 사용된 기술

- **Web Framework**: Gin
- **ORM**: GORM
- **Database**: SQLite
- **Validation**: Gin Binding

## API 엔드포인트

### 사용자 관리

| 메서드 | 엔드포인트 | 설명 |
|--------|------------|------|
| GET | `/api/users` | 모든 사용자 조회 |
| GET | `/api/users/:id` | 특정 사용자 조회 |
| POST | `/api/users` | 새 사용자 생성 |
| PUT | `/api/users/:id` | 사용자 정보 수정 |
| DELETE | `/api/users/:id` | 사용자 삭제 (소프트 삭제) |

### 요청/응답 예시

#### 사용자 생성 (POST /api/users)
```json
{
  "name": "홍길동",
  "email": "hong@example.com",
  "age": 30
}
```

#### 사용자 수정 (PUT /api/users/:id)
```json
{
  "name": "홍길동",
  "age": 31
}
```

#### 응답 형식
```json
{
  "success": true,
  "message": "사용자가 성공적으로 생성되었습니다.",
  "data": {
    "id": 1,
    "name": "홍길동",
    "email": "hong@example.com",
    "age": 30,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

## 설치 및 실행

### 1. 의존성 설치
```bash
go mod tidy
```

### 2. 서버 실행
```bash
go run main.go
```

서버는 기본적으로 `http://localhost:8080`에서 실행됩니다.

### 3. 환경 변수 설정 (선택사항)
```bash
export HTTP_PORT=3000
```

## 프로젝트 구조

```
go-test/
├── main.go              # 메인 애플리케이션 파일
├── go.mod               # Go 모듈 파일
├── go.sum               # 의존성 체크섬
├── data.db              # SQLite 데이터베이스 파일 (자동 생성)
├── database/
│   └── database.go      # GORM 데이터베이스 연결 및 초기화
├── models/
│   └── user.go          # GORM 사용자 모델 정의
├── handlers/
│   └── user_handler.go  # Gin API 핸들러 함수들
├── templates/
│   └── index.html       # API 문서 HTML 템플릿
└── README.md            # 프로젝트 문서
```

## 데이터베이스 스키마 (GORM 자동 생성)

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    age INTEGER NOT NULL,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
```

## GORM 모델 특징

- **자동 마이그레이션**: `AutoMigrate()`로 테이블 자동 생성
- **소프트 삭제**: `gorm.DeletedAt`으로 삭제된 레코드 보존
- **자동 타임스탬프**: `created_at`, `updated_at` 자동 관리
- **유니크 인덱스**: 이메일 필드에 유니크 제약 조건
- **검증**: Gin binding을 통한 요청 데이터 검증

## 테스트

### curl 명령어 예시

#### 모든 사용자 조회
```bash
curl http://localhost:8080/api/users
```

#### 특정 사용자 조회
```bash
curl http://localhost:8080/api/users/1
```

#### 새 사용자 생성
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"홍길동","email":"hong@example.com","age":30}'
```

#### 사용자 정보 수정
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"홍길동","age":31}'
```

#### 사용자 삭제 (소프트 삭제)
```bash
curl -X DELETE http://localhost:8080/api/users/1
```

## Gin vs Echo 비교

| 기능 | Gin | Echo |
|------|-----|------|
| 성능 | 매우 빠름 | 빠름 |
| 미들웨어 | 풍부한 내장 미들웨어 | 기본 미들웨어 |
| 바인딩 | 강력한 바인딩 기능 | 기본 바인딩 |
| 검증 | 내장 검증 | 외부 라이브러리 필요 |
| 커뮤니티 | 매우 활발 | 활발 |

## GORM vs Raw SQL 비교

| 기능 | GORM | Raw SQL |
|------|------|---------|
| 생산성 | 높음 | 낮음 |
| 타입 안전성 | 높음 | 낮음 |
| 마이그레이션 | 자동 | 수동 |
| 쿼리 빌더 | 강력함 | 없음 |
| 성능 | 약간 느림 | 빠름 |

## Docker 실행

```bash
# 이미지 빌드
docker build -t go-user-api .

# 컨테이너 실행
docker run -p 8080:8080 go-user-api
```

## 라이센스

MIT License
