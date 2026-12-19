# A small task list. Checked with ruby -c; defines names only.
class Task
  attr_reader :title, :tags, :done

  def initialize(title, tags: [], done: false)
    @title = title
    @tags = tags
    @done = done
  end

  def to_s
    mark = done ? "[x]" : "[ ]"
    "#{mark} #{title} (#{tags.join(', ')})"
  end
end

class TaskList
  def initialize(tasks = [])
    @tasks = tasks
  end

  def open_by_tag(tag)
    @tasks.reject(&:done).select { |t| t.tags.include?(tag) }
  end

  def summary
    counts = @tasks.group_by(&:done).transform_values(&:size)
    { open: counts.fetch(false, 0), done: counts.fetch(true, 0) }
  end
end
