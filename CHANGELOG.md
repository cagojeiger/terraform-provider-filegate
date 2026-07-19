## 0.3.0

BREAKING CHANGES:

* **Removed Resource:** `filegate_binding` — 배치 엣지 리소스를 제거한다. client가 base storage를 직접 소유한다.
* `filegate_client`는 이제 `storage_id`(base storage)를 필수로 요구한다 — client의 id가 곧 S3 버킷이다.
* `intent` 개념을 제거한다.

## 0.2.0 (2026-07-19)

BREAKING CHANGES:

* 운영자 API 경로를 서버 관례(`/api/admin/v1`)에 맞춰 갱신 (#2)

FEATURES:

* **New Resource:** `filegate_storage_s3` — S3 호환 저장 공간 등록
* **New Resource:** `filegate_storage_fs` — 로컬/NFS 파일시스템 저장 공간 등록
* **New Resource:** `filegate_client` — 서비스 신원 등록
* **New Resource:** `filegate_client_key` — 클라이언트 키 해시 등록
* **New Resource:** `filegate_client_s3_credential` — 서비스용 S3(SigV4) 자격증명 발급
* **New Resource:** `filegate_binding` — 클라이언트 intent를 storage에 잇는 연결
