require "open3"
require "rake/clean"

BUILD_DIR = File.expand_path("build", __dir__)
INSTALL_DIR = File.expand_path(ENV.fetch("INSTALL_DIR", "~/.local/bin"))
MOD_DIR = File.expand_path("diff-review", __dir__)
CLAUDE_DIR = File.expand_path(ENV.fetch("CLAUDE_CONFIG_DIR", "~/.claude"))
AGENTS_DIR = File.expand_path(ENV.fetch("AGENTS_CONFIG_DIR", "~/.agents"))
MOD_LINK = File.join(CLAUDE_DIR, "skills", "diff-review")
TOOLS = FileList["*/go.mod"].pathmap("%d")
UPLOAD_SCRIPT = "screenshot-upload/screenshot-upload"
UPLOAD_SKILL_DIR = File.expand_path("screenshot-upload/skill", __dir__)
UPLOAD_SKILL_LINKS = [AGENTS_DIR, CLAUDE_DIR].map { File.join(it, "skills", "screenshot-upload") }

PROFILES = {
  dev: [],
  release: ["-trimpath", "-buildvcs=false", "-ldflags=-s -w"]
}

CLOBBER.include(BUILD_DIR)

def go(tool, *args, env: {})
  sh(env, "go", *args, chdir: tool)
end

def link_folder(target, path)
  if File.symlink?(path)
    rm(path)
  elsif File.exist?(path)
    abort("#{path} exists and is not a link: remove it first")
  end
  mkdir_p(File.dirname(path))
  ln_s(target, path)
end

def unlink_folder(target, path)
  rm(path) if File.symlink?(path) && File.readlink(path) == target
end

def sources(tool)
  FileList["#{tool}/**/*.go", "#{tool}/go.mod", "#{tool}/go.sum"].exclude("**/*_test.go")
end

TOOLS.each do |tool|
  namespace tool do
    PROFILES.each do |profile, flags|
      binary = File.join(BUILD_DIR, profile.to_s, tool)

      file binary => sources(tool) do
        go(tool, "build", *flags, "-o", binary, ".", env: {"CGO_ENABLED" => "0"})
      end

      desc "Build #{tool} for #{profile}"
      task profile => binary
    end

    desc "Run the #{tool} tests"
    task :test do
      go(tool, "test", "./...")
    end

    desc "Check the format of #{tool} and vet it"
    task :lint do
      unformatted = `cd #{tool} && gofmt -l .`.split
      abort("gofmt: #{unformatted.join(", ")} not formatted") unless unformatted.empty?
      go(tool, "vet", "./...")
    end

    desc "Install the release build of #{tool} into #{INSTALL_DIR}"
    task install: :release do
      mkdir_p(INSTALL_DIR)
      install(File.join(BUILD_DIR, "release", tool), INSTALL_DIR, mode: 0o755)
    end
  end
end

{
  dev: "Build every tool for development",
  release: "Build every tool for release",
  test: "Run every tool's tests",
  lint: "Check the format of every tool and vet it",
  install: "Install the release build of every tool into #{INSTALL_DIR}"
}.each do |name, description|
  desc description
  task name => TOOLS.map { "#{it}:#{name}" }
end

namespace "diff-review" do
  desc "Validate the diff-review mod"
  task :lint do
    sh("claude", "plugin", "validate", "--strict", "diff-review")
  end

  desc "Run the diff-review mod tests"
  task :test do
    sh("claude", "plugin", "test", "diff-review")
  end

  desc "Link the diff-review mod into Claude Code and install claude-review"
  task install: "claude-review:install" do
    link_folder(MOD_DIR, MOD_LINK)
    puts("Start a new Claude Code session, or run /reload-plugins, to load diff-review@skills-dir")
  end

  desc "Remove the diff-review mod link"
  task :uninstall do
    unlink_folder(MOD_DIR, MOD_LINK)
  end
end

namespace "screenshot-upload" do
  desc "Check the syntax of screenshot-upload"
  task :lint do
    FileList[UPLOAD_SCRIPT, "screenshot-upload/tests/*.rb"].each do |path|
      output, status = Open3.capture2e("ruby", "-wc", path)
      abort("#{path}: #{output}") unless status.success? && output.strip == "Syntax OK"
    end
  end

  desc "Run the screenshot-upload tests"
  task :test do
    ruby("screenshot-upload/tests/screenshot_upload_test.rb")
  end

  desc "Install screenshot-upload into #{INSTALL_DIR} and link its skill"
  task :install do
    mkdir_p(INSTALL_DIR)
    install(UPLOAD_SCRIPT, INSTALL_DIR, mode: 0o755)
    UPLOAD_SKILL_LINKS.each { link_folder(UPLOAD_SKILL_DIR, it) }
  end

  desc "Remove the screenshot-upload skill links"
  task :uninstall do
    UPLOAD_SKILL_LINKS.each { unlink_folder(UPLOAD_SKILL_DIR, it) }
  end
end

task install: %w[diff-review:install screenshot-upload:install]
task lint: %w[diff-review:lint screenshot-upload:lint]
task test: %w[diff-review:test screenshot-upload:test]

task default: %i[lint test dev]
