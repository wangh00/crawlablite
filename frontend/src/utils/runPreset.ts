// Presets change parameters only. Never restore stale commands, nodes or destinations.
export const parameterPatch = (preset: Pick<RunParameterPreset, 'param' | 'use_args' | 'args' | 'timeout_seconds'>): Partial<SpiderRunOptions> => ({
  param: preset.use_args ? '' : (preset.param || ''),
  use_args: !!preset.use_args,
  args: preset.use_args ? [...(preset.args || [])] : [],
  timeout_seconds: preset.timeout_seconds || 0,
});
export const presetFromOptions = (options: SpiderRunOptions, name: string, id = ''): RunParameterPreset => ({
  id, name: name.trim(), param: options.use_args ? '' : (options.param || ''),
  use_args: !!options.use_args, args: options.use_args ? [...(options.args || [])] : [],
  timeout_seconds: options.timeout_seconds || 0,
});
