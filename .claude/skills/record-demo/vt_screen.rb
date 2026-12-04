# frozen_string_literal: true

require "strscan"

class VTScreen
  Cell = Struct.new(:char, :fg, :bg, :bold, :dim, :italic, :underline, keyword_init: true)

  SGR_PATTERN = /\e\[([0-9;:]*)([A-Za-z])/

  attr_reader :rows

  def self.parse(text, cols:, rows:, palette:)
    new(cols, rows, palette).tap { |screen| screen.feed(text) }
  end

  def initialize(cols, rows, palette)
    @cols = cols
    @row_count = rows
    @palette = palette
    @rows = Array.new(rows) { blank_row }
  end

  def feed(text)
    text.split(/\r?\n/).first(@row_count).each_with_index do |line, y|
      parse_line(line, @rows[y])
    end
  end

  def text
    @rows.map { |row| row.map(&:char).join.rstrip }.join("\n")
  end

  private

  def blank_row
    Array.new(@cols) { Cell.new(char: " ") }
  end

  def parse_line(line, row)
    style = {}
    col = 0
    scanner = StringScanner.new(line)
    until scanner.eos?
      if scanner.scan(SGR_PATTERN)
        col = control(scanner[1], scanner[2], style, row, col)
      elsif scanner.scan(/\r/)
        col = 0
      elsif scanner.skip(/\e./m)
        col
      else
        char = scanner.getch
        row[col] = cell(char, style) if col < @cols
        col += 1
      end
    end
  end

  def control(params, final, style, row, col)
    count = [params.to_i, 1].max
    case final
    when "m"
      apply_sgr(style, params)
    when "X"
      count.times { |i| row[col + i] = cell(" ", style) if col + i < @cols }
    when "C"
      col += count
    when "D"
      col = [col - count, 0].max
    when "G"
      col = count - 1
    end
    col
  end

  def cell(char, style)
    fg = style[:fg]
    bg = style[:bg]
    fg, bg = (bg || :background), (fg || :foreground) if style[:reverse]
    Cell.new(char: char, fg: fg, bg: bg, bold: style[:bold], dim: style[:dim],
             italic: style[:italic], underline: style[:underline])
  end

  def apply_sgr(style, params)
    codes = params.split(/[;:]/).map(&:to_i)
    codes = [0] if codes.empty?
    until codes.empty?
      code = codes.shift
      case code
      when 0 then style.clear
      when 1 then style[:bold] = true
      when 2 then style[:dim] = true
      when 3 then style[:italic] = true
      when 4 then style[:underline] = true
      when 7 then style[:reverse] = true
      when 22 then style.delete(:bold)
                   style.delete(:dim)
      when 23 then style.delete(:italic)
      when 24 then style.delete(:underline)
      when 27 then style.delete(:reverse)
      when 30..37 then style[:fg] = @palette[code - 30]
      when 38 then style[:fg] = extended_color(codes)
      when 39 then style.delete(:fg)
      when 40..47 then style[:bg] = @palette[code - 40]
      when 48 then style[:bg] = extended_color(codes)
      when 49 then style.delete(:bg)
      when 90..97 then style[:fg] = @palette[code - 90 + 8]
      when 100..107 then style[:bg] = @palette[code - 100 + 8]
      end
    end
  end

  def extended_color(codes)
    case codes.shift
    when 5 then @palette[codes.shift]
    when 2 then format("#%02x%02x%02x", *codes.shift(3))
    end
  end
end
