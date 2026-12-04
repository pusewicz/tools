#!/usr/bin/env ruby
# frozen_string_literal: true

require "bundler/inline"

GEMS = proc do
  source "https://rubygems.org"
  gem "cairo", "~> 1.18"
end

begin
  gemfile(false, &GEMS)
rescue Bundler::GemNotFound
  gemfile(true, &GEMS)
end

require "fileutils"
require "find"
require "json"
require "open3"
require "optparse"
require "tmpdir"
require_relative "screen_painter"
require_relative "vt_screen"

ROOT = File.expand_path("../../..", __dir__)
OUTPUT = File.join(ROOT, "claude-review/docs/demo.gif")
BINARY = File.join(ROOT, "build/dev/claude-review")
FONT_CACHE = File.expand_path("~/Library/Caches/claude-review-demo")
FONT_DIRS = ["~/Library/Fonts", "/Library/Fonts", "~/.local/share/fonts", "/usr/local/share/fonts",
             "/usr/share/fonts"].map { |dir| File.expand_path(dir) }.freeze

FONTS = {
  iosevka: {
    cask: "font-iosevka",
    faces: {
      regular: ["Iosevka.ttc", "Iosevka Term", "Regular"],
      bold: ["Iosevka.ttc", "Iosevka Term", "Bold"],
      italic: ["Iosevka.ttc", "Iosevka Term", "Italic"],
      bold_italic: ["Iosevka.ttc", "Iosevka Term", "Bold Italic"]
    }
  },
  envy: {
    cask: "font-envy-code-r",
    faces: {
      regular: ["Envy Code R.ttf", "Envy Code R", "Regular"],
      bold: ["Envy Code R Bold.ttf", "Envy Code R", "Bold"],
      italic: ["Envy Code R Italic.ttf", "Envy Code R", "Italic"],
      bold_italic: ["Envy Code R Bold.ttf", "Envy Code R", "Bold"]
    }
  }
}.freeze

STYLES = {
  smooth: { font: :iosevka, font_size: 16, cell_width: 8, line_height: 20, scale: 1.5, antialias: true },
  pixel: { font: :envy, font_size: 13, cell_width: 7, line_height: 16, scale: 1, antialias: false }
}.freeze
FALLBACK_FONT = :iosevka

COLS = 120
ROWS = 32
PADDING = 18
TITLE_BAR = 30

BACKGROUND = "#011627"
FOREGROUND = "#d6deeb"
ANSI = %w[
  #011627 #ef5350 #22da6e #addb67 #82aaff #c792ea #21c7a8 #d6deeb
  #637777 #ef5350 #22da6e #ffeb95 #82aaff #c792ea #7fdbca #ffffff
].freeze

BASE_FILES = {
  "server.go" => <<~GO,
    package main

    import (
    	"log"
    	"net/http"
    )

    func main() {
    	mux := http.NewServeMux()
    	mux.HandleFunc("/orders", listOrders)
    	mux.HandleFunc("/orders/new", createOrder)

    	log.Println("listening on :8080")
    	log.Fatal(http.ListenAndServe(":8080", mux))
    }
  GO
  "orders.go" => <<~GO
    package main

    import (
    	"encoding/json"
    	"net/http"
    )

    type Order struct {
    	ID    int     `json:"id"`
    	Item  string  `json:"item"`
    	Total float64 `json:"total"`
    }

    var orders []Order

    func listOrders(w http.ResponseWriter, r *http.Request) {
    	json.NewEncoder(w).Encode(orders)
    }

    func createOrder(w http.ResponseWriter, r *http.Request) {
    	var o Order
    	json.NewDecoder(r.Body).Decode(&o)
    	o.ID = len(orders) + 1
    	orders = append(orders, o)
    	w.WriteHeader(http.StatusCreated)
    	json.NewEncoder(w).Encode(o)
    }
  GO
}.freeze

CHANGED_FILES = {
  "server.go" => <<~GO,
    package main

    import (
    	"log"
    	"net/http"
    	"time"
    )

    func main() {
    	mux := http.NewServeMux()
    	mux.HandleFunc("GET /orders", listOrders)
    	mux.HandleFunc("POST /orders", createOrder)

    	srv := &http.Server{
    		Addr:         ":8080",
    		Handler:      rateLimit(mux),
    		ReadTimeout:  5 * time.Second,
    		WriteTimeout: 10 * time.Second,
    	}
    	log.Println("listening on", srv.Addr)
    	log.Fatal(srv.ListenAndServe())
    }
  GO
  "orders.go" => <<~GO,
    package main

    import (
    	"encoding/json"
    	"net/http"
    	"sync"
    )

    type Order struct {
    	ID    int     `json:"id"`
    	Item  string  `json:"item"`
    	Total float64 `json:"total"`
    }

    var (
    	mu     sync.Mutex
    	orders []Order
    )

    func listOrders(w http.ResponseWriter, r *http.Request) {
    	mu.Lock()
    	defer mu.Unlock()
    	json.NewEncoder(w).Encode(orders)
    }

    func createOrder(w http.ResponseWriter, r *http.Request) {
    	var o Order
    	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
    		http.Error(w, err.Error(), http.StatusBadRequest)
    		return
    	}
    	mu.Lock()
    	o.ID = len(orders) + 1
    	orders = append(orders, o)
    	mu.Unlock()
    	w.WriteHeader(http.StatusCreated)
    	json.NewEncoder(w).Encode(o)
    }
  GO
  "ratelimit.go" => <<~GO
    package main

    import (
    	"net/http"
    	"time"
    )

    var tokens = make(chan struct{}, 20)

    func init() {
    	go func() {
    		for range time.Tick(50 * time.Millisecond) {
    			select {
    			case tokens <- struct{}{}:
    			default:
    			}
    		}
    	}()
    }

    func rateLimit(next http.Handler) http.Handler {
    	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    		select {
    		case <-tokens:
    			next.ServeHTTP(w, r)
    		default:
    			http.Error(w, "slow down", http.StatusTooManyRequests)
    		}
    	})
    }
  GO
}.freeze

STORY = [
  { hold: 2.0 },
  { keys: %w[l], hold: 0.8 },
  { keys: %w[j] * 11, hold: 0.6, frames: :each },
  { keys: %w[v], hold: 0.4 },
  { keys: %w[j] * 3, hold: 0.8, frames: :each },
  { keys: %w[c], hold: 0.6 },
  { type: "Is a package-level mutex enough? An orderStore type would be easier to test.", hold: 0.8 },
  { keys: %w[escape], hold: 1.8, expect: "orders.go:15-18" },
  { keys: ["]"], hold: 1.2 },
  { keys: %w[j] * 26, hold: 0.6, frames: :each },
  { keys: %w[c], hold: 0.4 },
  { type: "Set a Retry-After header on the 429.", hold: 0.8 },
  { keys: %w[escape], hold: 1.8, expect: "ratelimit.go:27" },
  { keys: ["]"], hold: 1.2 },
  { keys: %w[C], hold: 0.4 },
  { type: "Looks good otherwise. Please add tests for the rate limiter.", hold: 0.8 },
  { keys: %w[escape], hold: 1.8, expect: "3 draft comments" },
  { keys: %w[n], hold: 1.0 },
  { keys: %w[n], hold: 1.0 },
  { keys: %w[?], hold: 3.0 },
  { keys: %w[escape], hold: 0.6 },
  { keys: %w[S], hold: 2.5, expect: "Submit 3 comments to Claude?" },
  { keys: %w[n], hold: 2.0 }
].freeze

def run!(*cmd)
  out, status = Open3.capture2e(*cmd)
  abort "#{cmd.join(" ")} failed:\n#{out}" unless status.success?
  out
end

def pause(seconds)
  Kernel.sleep(seconds)
end

def palette
  colors = ANSI.dup
  levels = [0, 95, 135, 175, 215, 255]
  216.times do |i|
    colors << format("#%02x%02x%02x", levels[i / 36], levels[(i / 6) % 6], levels[i % 6])
  end
  24.times do |i|
    v = 8 + (i * 10)
    colors << format("#%02x%02x%02x", v, v, v)
  end
  colors
end

def installed_font(file, cask)
  path = FONT_DIRS.select { |dir| File.directory?(dir) }.lazy.filter_map do |dir|
    Find.find(dir).find { |candidate| File.basename(candidate) == file }
  end.first
  path || abort("#{file} is missing: brew install --cask #{cask}")
end

def face_index(path, family, style)
  faces = run!("fc-query", "--format=%{index}|%{family[0]}|%{style[0]}\n", path).lines.map { |line| line.chomp.split("|") }
  match = faces.find { |_, face_family, face_style| face_family == family && face_style == style }
  abort "#{path} has no #{family} #{style} face" unless match
  [match.first.to_i, faces.size]
end

def font_face_path(file, family, style, cask)
  path = installed_font(file, cask)
  index, count = face_index(path, family, style)
  return path if count == 1

  extracted = File.join(FONT_CACHE, "#{family} #{style} #{File.mtime(path).to_i}.ttf")
  return extracted if File.exist?(extracted)

  FileUtils.mkdir_p(FONT_CACHE)
  partial = "#{extracted}.part"
  run!("hb-subset", "--face-index=#{index}", "--unicodes=*", "--output-file=#{partial}", path)
  File.rename(partial, extracted)
  extracted
end

def font_paths(name)
  font = FONTS.fetch(name)
  font.fetch(:faces).transform_values { |(file, family, style)| font_face_path(file, family, style, font.fetch(:cask)) }
end

def painter(style)
  ScreenPainter.new(cols: COLS, rows: ROWS, scale: style.fetch(:scale), cell_width: style.fetch(:cell_width),
                    line_height: style.fetch(:line_height), font_size: style.fetch(:font_size),
                    padding: PADDING, title_bar: TITLE_BAR, background: BACKGROUND, foreground: FOREGROUND,
                    antialias: style.fetch(:antialias), fonts: font_paths(style.fetch(:font)),
                    fallback_fonts: -> { font_paths(FALLBACK_FONT) })
end

def parse(vt)
  VTScreen.parse(vt, cols: COLS, rows: ROWS, palette: palette)
end

def build_repo(dir)
  FileUtils.mkdir_p(dir)
  git = ["git", "-C", dir]
  run!(*git, "init", "-q", "-b", "main")
  run!(*git, "config", "user.name", "Demo")
  run!(*git, "config", "user.email", "demo@example.com")
  BASE_FILES.each { |name, body| File.write(File.join(dir, name), body) }
  run!(*git, "add", ".")
  run!(*git, "commit", "-q", "-m", "Initial API")
  CHANGED_FILES.each { |name, body| File.write(File.join(dir, name), body) }
end

class Terminal
  def self.start(repo)
    created = JSON.parse(run!("rex", "new", "claude-review-demo-#{Process.pid}", "--json"))
    session = created.fetch("session_id")
    window = JSON.parse(run!("rex", "window", "new", "review", "-s", session, "-c", repo,
                             "--shell=none", "--env", "COLORTERM=truecolor", "--json", "--",
                             "sh", "-c", 'read _; stty size; read _; exec "$0"', BINARY))
    terminal = new(session, window.fetch("block_ids").first)
    terminal.resize
    terminal.launch
    terminal
  end

  def launch
    press("enter")
    expected = "#{ROWS} #{COLS}"
    deadline = Time.now + 10
    until (last = run!("rex", "capture", "-s", @session, "-b", @block, "--trim").lines.last.to_s.strip) == expected
      abort "the pane is #{last.inspect} (rows columns), not #{expected.inspect}" if Time.now > deadline

      pause(0.1)
    end
    press("enter")
  end

  def initialize(session, block)
    @session = session
    @block = block
  end

  def resize
    args = { block_id: @block, args: { columns: COLS, rows: ROWS } }
    run!("rex", "api", "call", "-s", @session, "com.superlogical.terminal.resize", JSON.generate(args))
    query = { block_id: @block, args: {} }
    size = JSON.parse(run!("rex", "api", "call", "-s", @session, "com.superlogical.terminal.size", JSON.generate(query)))
    return if size["columns"] == COLS && size["rows"] == ROWS

    abort "terminal is #{size["columns"]}x#{size["rows"]}, not #{COLS}x#{ROWS}: a Rex client owns the block"
  end

  def capture
    run!("rex", "capture", "-s", @session, "-b", @block, "--format=vt")
  end

  def press(key)
    return type(key) if key.length == 1

    run!("rex", "send-key", "-s", @session, "-b", @block, key)
  end

  def type(text)
    run!("rex", "send", "-s", @session, "-b", @block, "--", text)
  end

  def settle(before)
    deadline = Time.now + 1.5
    current = capture
    while current == before && Time.now < deadline
      pause(0.05)
      current = capture
    end
    loop do
      pause(0.08)
      again = capture
      return again if again == current

      current = again
    end
  end

  def stop
    run!("rex", "kill", @session)
  end
end

def record(terminal)
  previous = terminal.settle(wait_for_start(terminal))
  expect_colors(previous)
  frames = [[previous, 0]]
  STORY.each do |step|
    step.fetch(:type, "").scan(/.{1,3}/m).each do |chunk|
      terminal.type(chunk)
      previous = terminal.settle(previous)
      frames << [previous, 0.05]
    end
    step.fetch(:keys, []).each do |key|
      terminal.press(key)
      previous = terminal.settle(previous)
      frames << [previous, 0.09] if step[:frames] == :each
    end
    frames << [previous, 0] if step[:keys] && step[:frames] != :each
    frames[-1][1] = step.fetch(:hold)
    expect(previous, step[:expect]) if step[:expect]
  end
  frames
end

def wait_for_start(terminal)
  deadline = Time.now + 15
  loop do
    vt = terminal.capture
    return vt if parse(vt).text.include?("files changed against")
    abort "claude-review did not start:\n#{parse(vt).text}" if Time.now > deadline

    pause(0.1)
  end
end

def expect_colors(vt)
  return if vt.include?("\e[48;2;")

  abort "the capture has no 24-bit colors: claude-review did not detect a true-color terminal"
end

def expect(vt, text)
  screen = parse(vt).text
  return if screen.include?(text)

  abort "expected #{text.inspect} on screen, got:\n#{screen}"
end

def encode(pngs, durations, work, output)
  list = File.join(work, "frames.txt")
  lines = pngs.zip(durations).flat_map { |png, d| ["file '#{png}'", "duration #{format("%.2f", d)}"] }
  lines << "file '#{pngs.last}'"
  File.write(list, "#{lines.join("\n")}\n")
  FileUtils.mkdir_p(File.dirname(output))
  filter = "split[a][b];[a]palettegen=max_colors=128:stats_mode=full[p];" \
           "[b][p]paletteuse=dither=none:diff_mode=rectangle"
  raw = File.join(work, "raw.gif")
  run!("ffmpeg", "-y", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", list,
       "-filter_complex", filter, "-fps_mode", "vfr", "-loop", "0", raw)
  run!("gifsicle", "-O3", raw, "-o", output)
end

def frame_path(work, index, extension)
  File.join(work, format("frame-%03d.%s", index, extension))
end

def save_frames(frames, work)
  frames.each_with_index { |(vt, _), i| File.write(frame_path(work, i, "vt"), vt) }
  File.write(File.join(work, "durations.json"), JSON.generate(frames.map(&:last)))
end

def load_frames(work)
  durations = JSON.parse(File.read(File.join(work, "durations.json")))
  durations.each_with_index.map { |duration, i| [File.read(frame_path(work, i, "vt")), duration] }
end

def record_frames(work)
  run!("rake", "-f", File.join(ROOT, "Rakefile"), "-C", ROOT, "claude-review:dev")
  repo = File.join(work, "shop-api")
  FileUtils.rm_rf(repo)
  build_repo(repo)
  terminal = Terminal.start(repo)
  begin
    frames = record(terminal)
  ensure
    terminal.stop
  end
  save_frames(frames, work)
  frames
end

def options
  result = { style: :pixel, render_only: false, output: OUTPUT }
  OptionParser.new do |parser|
    parser.banner = "Usage: record.rb [--style NAME] [--render-only] [--output FILE]"
    parser.on("--style NAME", STYLES.keys.map(&:to_s), "look: #{STYLES.keys.join(", ")}") { |name| result[:style] = name.to_sym }
    parser.on("--render-only", "paint the frames saved in DEMO_WORK again") { result[:render_only] = true }
    parser.on("--output FILE", "write the GIF to FILE") { |file| result[:output] = File.expand_path(file) }
  end.parse!
  abort "--render-only needs DEMO_WORK" if result[:render_only] && !ENV.key?("DEMO_WORK")
  result
end

def main
  settings = options
  style = STYLES.fetch(settings[:style])
  work = ENV.fetch("DEMO_WORK") { Dir.mktmpdir("claude-review-demo") }
  FileUtils.mkdir_p(work)
  frames = settings[:render_only] ? load_frames(work) : record_frames(work)
  screen_painter = painter(style)
  pngs = frames.each_with_index.map do |(vt, _), i|
    png = frame_path(work, i, "png")
    screen_painter.paint(parse(vt), png)
    png
  end
  output = settings[:output]
  encode(pngs, frames.map(&:last), work, output)
  puts "#{frames.size} frames in #{work}"
  puts "wrote #{output} (#{File.size(output) / 1024} KiB)"
end

main
