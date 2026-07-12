terraform {
  required_providers {
    filegate = {
      source = "cagojeiger/filegate"
    }
  }
}

provider "filegate" {
  endpoint = "http://127.0.0.1:8080"
  # token은 env FILEGATE_OPERATOR_TOKEN으로 공급한다.
}
