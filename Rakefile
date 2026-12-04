require "rake/clean"

BUILD_DIR = File.expand_path("build", __dir__)
INSTALL_DIR = File.expand_path(ENV.fetch("INSTALL_DIR", "~/.local/bin"))
MOD_DIR = File.expand_path("diff-review", __dir__)
MOD_LINK = File.join(File.expand_path(ENV.fetch("CLAUDE_CONFIG_DIR", "~/.claude")), "skills", "diff-review")
TOOLS = FileList["*/go.mod"].pathmap("%d")

PROFILES = {
  dev: [],
  release: ["-trimpath", "-buildvcs=false", "-ldflags=-s -w"]
}

CLOBBER.include(BUILD_DIR)

def go(tool, *args, env: {})
  sh(env, "go", *args, chdir: tool)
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
    if File.symlink?(MOD_LINK)
      rm(MOD_LINK)
    elsif File.exist?(MOD_LINK)
      abort("#{MOD_LINK} exists and is not a link: remove it first")
    end
    mkdir_p(File.dirname(MOD_LINK))
    ln_s(MOD_DIR, MOD_LINK)
    puts("Start a new Claude Code session, or run /reload-plugins, to load diff-review@skills-dir")
  end

  desc "Remove the diff-review mod link"
  task :uninstall do
    rm(MOD_LINK) if File.symlink?(MOD_LINK) && File.readlink(MOD_LINK) == MOD_DIR
  end
end

task install: "diff-review:install"
task lint: "diff-review:lint"
task test: "diff-review:test"

task default: %i[lint test dev]
