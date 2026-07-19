terraform {
  required_providers {
    filegate = {
      source = "cagojeiger/filegate"
    }
  }
}

# endpoint/token은 env로도 주입된다(블록에서 생략 시). 시크릿을 코드에 두지
# 않도록 CI/로컬 모두 env 방식을 권장한다:
#   FILEGATE_ENDPOINT        예: https://filegate.example.com (로컬: http://127.0.0.1:8080)
#   FILEGATE_OPERATOR_TOKEN  운영자 토큰 (Sensitive)
provider "filegate" {}

# 또는 endpoint만 명시하고 토큰은 env로 (로컬 개발):
# provider "filegate" {
#   endpoint = "http://127.0.0.1:8080" # token은 env FILEGATE_OPERATOR_TOKEN
# }
