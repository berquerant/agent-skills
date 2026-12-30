variable "IMAGE_TAG" {
  default = "dev"
}

variable "IMAGE_REGISTRY" {
  default = "ghcr.io/berquerant/agent-skills"
}

variable "VERSION" {
  default = "dev"
}

variable "COMMIT" {
  default = "unknown"
}

variable "BUILD_TIME" {
  default = "unknown"
}

function "gentags" {
  params = [image_name]
  result = ["${IMAGE_REGISTRY}/${image_name}:${IMAGE_TAG}"]
}

group "default" {
  targets = ["agent-skills-mcp", "agent-skills-lint"]
}

target "_common" {
  context    = "."
  dockerfile = "Dockerfile"
  args = {
    VERSION    = "${VERSION}"
    COMMIT     = "${COMMIT}"
    BUILD_TIME = "${BUILD_TIME}"
  }
}

target "agent-skills-mcp" {
  inherits = ["_common"]
  target   = "agent-skills-mcp"
  tags     = gentags("agent-skills-mcp")
}

target "agent-skills-lint" {
  inherits = ["_common"]
  target   = "agent-skills-lint"
  tags     = gentags("agent-skills-lint")
}
