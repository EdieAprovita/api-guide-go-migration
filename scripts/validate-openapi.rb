#!/usr/bin/env ruby
require 'yaml'

path = ARGV.fetch(0, 'internal/httpapi/openapi.yaml')
spec = YAML.safe_load_file(path, aliases: true)
abort 'OpenAPI must declare version 3.0.x' unless spec.fetch('openapi', '').start_with?('3.0.')
abort 'OpenAPI paths are missing' unless spec['paths'].is_a?(Hash)
operations = %w[get put post delete options head patch trace]
spec.fetch('paths').each do |path, item|
  next unless item.is_a?(Hash)
  operations.each do |method|
    operation = item[method]
    next unless operation
    unless operation.is_a?(Hash) && operation['responses'].is_a?(Hash) && !operation['responses'].empty?
      abort "#{path} #{method.upcase}: responses must be a non-empty object"
    end
    operation['responses'].each do |status, response|
      unless status.to_s.match?(/\A(default|[1-5][0-9]{2})\z/) && response.is_a?(Hash) && (response['$ref'] || response['description'].is_a?(String))
        abort "#{path} #{method.upcase}: invalid response #{status}"
      end
    end
  end
end

errors = []
walk = lambda do |value, location|
  case value
  when Hash
    value.each do |key, child|
      if key == '$ref' && child.is_a?(String) && child.start_with?('#/')
        target = child.delete_prefix('#/').split('/').map { |part| part.gsub('~1', '/').gsub('~0', '~') }
        resolved = target.reduce(spec) { |node, part| node.is_a?(Hash) ? node[part] : nil }
        errors << "#{location}: unresolved #{child}" if resolved.nil?
      end
      walk.call(child, "#{location}/#{key}")
    end
  when Array
    value.each_with_index { |child, index| walk.call(child, "#{location}/#{index}") }
  end
end
walk.call(spec, '$')
abort errors.join("\n") unless errors.empty?
puts "OpenAPI OK: #{path}"
