# frozen_string_literal: true

require "open3"

class ScreenPainter
  BOX_LINES = {
    0x2500 => [1, 1, 0, 0], 0x2501 => [2, 2, 0, 0], 0x2502 => [0, 0, 1, 1], 0x2503 => [0, 0, 2, 2],
    0x250C => [0, 1, 0, 1], 0x2510 => [1, 0, 0, 1], 0x2514 => [0, 1, 1, 0], 0x2518 => [1, 0, 1, 0],
    0x251C => [0, 1, 1, 1], 0x2524 => [1, 0, 1, 1], 0x252C => [1, 1, 0, 1], 0x2534 => [1, 1, 1, 0],
    0x253C => [1, 1, 1, 1], 0x2574 => [1, 0, 0, 0], 0x2575 => [0, 0, 1, 0], 0x2576 => [0, 1, 0, 0],
    0x2577 => [0, 0, 0, 1]
  }.freeze
  ROUNDED_CORNERS = { 0x256D => [1, 1], 0x256E => [-1, 1], 0x256F => [-1, -1], 0x2570 => [1, -1] }.freeze
  WINDOW_DOTS = %w[#ff5f57 #febc2e #28c840].freeze
  CIRCLE_CONTROL = 1 - 0.5523

  def initialize(cols:, rows:, scale:, cell_width:, line_height:, font_size:, padding:, title_bar:,
                 background:, foreground:, antialias:, fonts:, fallback_fonts:)
    @cols = cols
    @rows = rows
    @scale = scale
    @cell_width = integer(cell_width * scale)
    @cell_height = integer(line_height * scale)
    @font_size = font_size * scale
    @padding = integer(padding * scale)
    @title_bar = integer(title_bar * scale)
    @background = background
    @foreground = foreground
    @antialias = antialias ? Cairo::Antialias::DEFAULT : Cairo::Antialias::NONE
    @fonts = [load_fonts(fonts)]
    @fallback_fonts = fallback_fonts
    @line = [(font_size * scale * 0.075).round, 1].max
    @line += 1 if @line.odd? != @cell_width.odd?
  end

  def width
    (@cols * @cell_width) + (2 * @padding)
  end

  def height
    @title_bar + (@rows * @cell_height) + @padding
  end

  def paint(screen, png)
    surface = Cairo::ImageSurface.new(:rgb24, width, height)
    context = Cairo::Context.new(surface)
    context.antialias = @antialias
    context.font_options = font_options
    context.set_source_color(@background)
    context.paint
    paint_title_bar(context)
    screen.rows.each_with_index { |row, y| paint_backgrounds(context, row, y) }
    screen.rows.each_with_index { |row, y| paint_glyphs(context, row, y) }
    surface.write_to_png(png)
  end

  private

  def font_options
    options = Cairo::FontOptions.new
    options.antialias = @antialias
    options.hint_style = @antialias == Cairo::Antialias::NONE ? Cairo::HintStyle::FULL : Cairo::HintStyle::DEFAULT
    options
  end

  def coverage(path)
    charset, status = Open3.capture2("fc-query", "--format=%{charset}", path)
    raise "fc-query failed for #{path}" unless status.success?

    charset.split.map do |range|
      first, last = range.split("-").map(&:hex)
      first..(last || first)
    end
  end

  def integer(value)
      rounded = value.round
    raise ArgumentError, "#{value} is not a whole number of pixels" unless (value - rounded).abs < 1e-9

    rounded
  end

  def paint_title_bar(context)
    radius = 6 * @scale
    WINDOW_DOTS.each_with_index do |color, i|
      context.set_source_color(color)
      context.circle((20 + (i * 20)) * @scale, @title_bar / 2.0, radius)
      context.fill
    end
  end

  def origin(x, y)
    [@padding + (x * @cell_width), @title_bar + (y * @cell_height)]
  end

  def color(value, default)
    case value
    when nil then default
    when :background then @background
    when :foreground then @foreground
    else value
    end
  end

  def paint_backgrounds(context, row, y)
    row.each_with_index do |cell, x|
      next unless cell.bg

      left, top = origin(x, y)
      context.set_source_color(color(cell.bg, @background))
      context.rectangle(left, top, @cell_width, @cell_height)
      context.fill
    end
  end

  def paint_glyphs(context, row, y)
    row.each_with_index do |cell, x|
      next if cell.char == " "

      left, top = origin(x, y)
      rgb = Cairo::Color.parse(color(cell.fg, @foreground))
      context.set_source_rgba(rgb.red, rgb.green, rgb.blue, cell.dim ? 0.6 : 1.0)
      paint_cell(context, cell, left, top)
      paint_underline(context, left, top) if cell.underline
    end
  end

  def paint_cell(context, cell, left, top)
    code = cell.char.ord
    if BOX_LINES.key?(code)
      paint_box_lines(context, BOX_LINES.fetch(code), left, top)
    elsif ROUNDED_CORNERS.key?(code)
      paint_rounded_corner(context, *ROUNDED_CORNERS.fetch(code), left, top)
    elsif code.between?(0x2580, 0x2590)
      paint_block(context, code, left, top)
    else
      paint_text(context, cell, left, top)
    end
  end

  def paint_box_lines(context, weights, left, top)
    center_x = left + (@cell_width / 2)
    center_y = top + (@cell_height / 2)
    left_weight, right_weight, up_weight, down_weight = weights
    if left_weight.positive?
      half = thickness(left_weight) / 2
      context.rectangle(left, center_y - half, center_x - left + half, thickness(left_weight))
    end
    if right_weight.positive?
      half = thickness(right_weight) / 2
      context.rectangle(center_x - half, center_y - half, left + @cell_width - center_x + half, thickness(right_weight))
    end
    if up_weight.positive?
      half = thickness(up_weight) / 2
      context.rectangle(center_x - half, top, thickness(up_weight), center_y - top + half)
    end
    if down_weight.positive?
      half = thickness(down_weight) / 2
      context.rectangle(center_x - half, center_y - half, thickness(down_weight), top + @cell_height - center_y + half)
    end
    context.fill
  end

  def thickness(weight)
    @line * weight
  end

  def paint_rounded_corner(context, horizontal, vertical, left, top)
    center_x = left + (@cell_width / 2.0)
    center_y = top + (@cell_height / 2.0)
    radius = @cell_width / 2.0
    context.set_line_width(@line)
    context.set_line_cap(:butt)
    context.move_to(center_x, center_y + (vertical * @cell_height / 2.0))
    context.line_to(center_x, center_y + (vertical * radius))
    context.curve_to(center_x, center_y + (vertical * radius * CIRCLE_CONTROL),
                     center_x + (horizontal * radius * CIRCLE_CONTROL), center_y,
                     center_x + (horizontal * radius), center_y)
    context.line_to(center_x + (horizontal * @cell_width / 2.0), center_y)
    context.stroke
  end

  def paint_block(context, code, left, top)
    case code
    when 0x2580
      context.rectangle(left, top, @cell_width, @cell_height / 2)
    when 0x2581..0x2588
      size = (@cell_height * (code - 0x2580) / 8.0).round
      context.rectangle(left, top + @cell_height - size, @cell_width, size)
    when 0x2589..0x258F
      context.rectangle(left, top, (@cell_width * (0x2590 - code) / 8.0).round, @cell_height)
    when 0x2590
      context.rectangle(left + (@cell_width / 2), top, @cell_width / 2, @cell_height)
    end
    context.fill
  end

  def paint_text(context, cell, left, top)
    context.set_font_face(face(face_name(cell), cell.char.ord))
    context.set_font_size(@font_size)
    context.move_to(left, top + baseline(context))
    context.show_text(cell.char)
  end

  def load_fonts(paths)
    paths.transform_values { |path| [Cairo::FreeTypeFontFace.new(path), coverage(path)] }
  end

  def face(name, code)
    found = covering_face(name, code)
    return found if found

    if @fallback_fonts
      @fonts << load_fonts(@fallback_fonts.call)
      @fallback_fonts = nil
      found = covering_face(name, code)
      return found if found
    end
    raise ArgumentError, format("no font has U+%04X", code)
  end

  def covering_face(name, code)
    @fonts.each do |faces|
      font_face, ranges = faces.fetch(name)
      return font_face if ranges.any? { |range| range.cover?(code) }
    end
    nil
  end

  def face_name(cell)
    return :bold_italic if cell.bold && cell.italic
    return :bold if cell.bold
    return :italic if cell.italic

    :regular
  end

  def baseline(context)
    @baseline ||= begin
      context.set_font_face(@fonts.first.fetch(:regular).first)
      context.set_font_size(@font_size)
      extents = context.font_extents
      (((@cell_height - (extents.ascent + extents.descent)) / 2.0) + extents.ascent).round
    end
  end

  def paint_underline(context, left, top)
    context.rectangle(left, top + baseline(context) + @line, @cell_width, @line)
    context.fill
  end
end
