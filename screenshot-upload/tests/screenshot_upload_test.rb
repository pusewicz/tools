# frozen_string_literal: true

require "bundler/inline"

gemfile do
  source "https://rubygems.org"
  gem "minitest", "~> 5.0"
  gem "aws-sigv4"
  gem "webrick"
end

require "minitest/autorun"
require "fileutils"
require "json"
require "open3"
require "tmpdir"
require "uri"
require "zlib"

SCRIPT = File.expand_path("../screenshot-upload", __dir__)
ACCESS_KEY = "a" * 32
SECRET_KEY = "b" * 64
PUBLIC_URL = "https://files.example.com"
PNG_SIGNATURE = "\x89PNG\r\n\x1A\n".b

class FakeBucket < WEBrick::HTTPServlet::AbstractServlet
  def initialize(server, objects)
    super(server)
    @objects = objects
  end

  def do_PUT(request, response)
    unless signed?(request)
      response.status = 403
      response.body = "<Error><Code>SignatureDoesNotMatch</Code></Error>"
      return
    end
    key = URI.decode_uri_component(request.unparsed_uri).delete_prefix("/shots/").b
    @objects[key] = { body: request.body, type: request["content-type"], cache: request["cache-control"] }
  end

  def signed?(request)
    names = request["authorization"][/SignedHeaders=([^,]+)/, 1].split(";")
    signer = Aws::Sigv4::Signer.new(
      service: "s3", region: "auto", access_key_id: ACCESS_KEY, secret_access_key: SECRET_KEY, uri_escape_path: false
    )
    expected = signer.sign_request(
      http_method: "PUT", url: "http://#{request["host"]}#{request.unparsed_uri}",
      headers: names.to_h { |name| [name, request[name]] }, body: request.body.to_s
    )
    expected.headers["authorization"] == request["authorization"]
  end
end

class ScreenshotUploadTest < Minitest::Test
  def setup
    @root = Dir.mktmpdir
    @objects = {}
    @server = WEBrick::HTTPServer.new(
      Port: 0, BindAddress: "127.0.0.1", AccessLog: [], Logger: WEBrick::Log.new(File::NULL)
    )
    @server.mount("/", FakeBucket, @objects)
    @thread = Thread.new { @server.start }
    @config = {
      "endpoint" => "http://127.0.0.1:#{@server.config[:Port]}", "bucket" => "shots",
      "public_url" => PUBLIC_URL, "access_key_id" => ACCESS_KEY
    }
    @env = {
      "SCREENSHOT_UPLOAD_CONFIG" => File.join(@root, "config.json"),
      "SCREENSHOT_UPLOAD_SECRET_ACCESS_KEY" => SECRET_KEY, "RUBYOPT" => nil, "RUBYLIB" => nil
    }
    File.write(@env["SCREENSHOT_UPLOAD_CONFIG"], JSON.generate(@config))
  end

  def teardown
    @server.shutdown
    @thread.join
    FileUtils.rm_rf(@root)
  end

  def write(name, body)
    path = File.join(@root, name)
    FileUtils.mkdir_p(File.dirname(path))
    File.binwrite(path, body)
    path
  end

  def upload(*arguments)
    output, error, status = Open3.capture3(@env, SCRIPT, *arguments)
    assert status.success?, error
    output.lines(chomp: true)
  end

  def assert_refused(message, *arguments)
    _, error, status = Open3.capture3(@env, SCRIPT, *arguments)
    refute status.success?
    assert_includes error, message
    assert_empty @objects
  end

  def chunk(type, data)
    [data.bytesize].pack("N") + type.b + data.b + [Zlib.crc32(type.b + data.b)].pack("N")
  end

  def test_prints_links_in_order
    lines = upload(write("before (1).jpg", "one"), write("run.log", "two"))
    assert_match(%r{\A!\[before 1\]\(#{PUBLIC_URL}/\h{32}\.jpg\)\z}, lines[0])
    assert_match(%r{\A\[run\]\(#{PUBLIC_URL}/\h{32}\.log\)\z}, lines[1])
    assert_equal %w[one two], @objects.values.map { |object| object[:body] }
    assert_equal ["image/jpeg", "text/plain; charset=utf-8"], @objects.values.map { |object| object[:type] }
    assert_equal ["public, max-age=300"], @objects.values.map { |object| object[:cache] }.uniq
  end

  def test_removes_png_metadata_only_from_the_upload
    header = chunk("IHDR", "h" * 13)
    pixels = chunk("IDAT", "pixels")
    tail = chunk("IEND", "")
    original = PNG_SIGNATURE + header + chunk("tEXt", "private") + chunk("eXIf", "place") + pixels + chunk("tIME", "1234567") + tail
    path = write("shot.png", original + "trailing")
    upload(path)
    assert_equal PNG_SIGNATURE + header + pixels + tail, @objects.values.first[:body]
    assert_equal original + "trailing", File.binread(path)
  end

  def test_refuses_bad_png_images
    assert_refused("Not a PNG image", write("fake.png", "text"))
    assert_refused("Damaged PNG image", write("short.png", PNG_SIGNATURE + chunk("IHDR", "h" * 13)))
  end

  def test_directory_with_index_prints_one_link
    write("site/index.html", "page")
    write("site/art/a b+ü.js", "code")
    lines = upload("--as", "game/main", File.join(@root, "site"))
    assert_equal ["[site](#{PUBLIC_URL}/game/main/index.html)"], lines
    assert_equal ["game/main/art/a b+ü.js".b, "game/main/index.html".b], @objects.keys
    assert_equal ["public, no-cache, no-transform"], @objects.values.map { |object| object[:cache] }.uniq
  end

  def test_directory_without_index_prints_every_link
    write("shots/one.txt", "1")
    write("shots/two.txt", "2")
    lines = upload(File.join(@root, "shots"))
    assert_equal 2, lines.size
    assert_match(%r{\A\[one\]\(#{PUBLIC_URL}/\h{32}/one\.txt\)\z}, lines[0])
    assert_equal 1, @objects.keys.map { |key| key.split("/").first }.uniq.size
  end

  def test_refuses_unsafe_files
    [".env", "server.pem", "id_rsa", "my-credentials.txt"].each do |name|
      assert_refused("looks like a secret", write(name, "x"))
    end
    write("site/index.html", "page")
    write("site/.env", "x")
    assert_refused("looks like a secret", File.join(@root, "site"))
    link = File.join(@root, "link.txt")
    File.symlink(write("target.txt", "x"), link)
    assert_refused("Not a regular file", link)
  end

  def test_refuses_bad_arguments
    file = write("a.txt", "a")
    assert_refused("Usage:")
    assert_refused("Usage:", "--unknown", file)
    assert_refused("Usage:", "--as", "game/main", file)
    assert_refused("two or more parts", "--as", "Game", @root)
    assert_refused("Cannot read", File.join(@root, "gone.txt"))
  end

  def test_reports_bad_config_and_secret
    file = write("a.txt", "a")
    @env["SCREENSHOT_UPLOAD_SECRET_ACCESS_KEY"] = "short"
    assert_refused("is not a 64-character Secret Access Key", file)
    File.write(@env["SCREENSHOT_UPLOAD_CONFIG"], JSON.generate(@config.merge("bucket" => "A")))
    assert_refused("Missing or invalid bucket", file)
  end

  def test_reports_a_refused_upload
    @env["SCREENSHOT_UPLOAD_SECRET_ACCESS_KEY"] = "c" * 64
    assert_refused("HTTP 403 SignatureDoesNotMatch", write("a.txt", "a"))
  end
end
