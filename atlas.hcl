variable "envfile" {
    type    = string
    default = ".env"
}

locals {
    envfile = {
        for line in split("\n", file(var.envfile)):
            split("=", trimspace(line))[0] => regex("=(.*)", trimspace(line))[0]
        if !startswith(trimspace(line), "#") && length(split("=", trimspace(line))) > 1
    }
}
data "external_schema" "gorm" {
  program = [
    "go",
    "run",
    "-mod=mod",
    "./cmd/loader",
  ]
}
env "gorm" {
  src = data.external_schema.gorm.url
  url = local.envfile["DATABASE_URL"]
  dev = "docker://postgres/17/dev"
  migration {
    dir = "file://db/migrations"
    revisions_schema = "public"
  }
  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}