export interface PipelineCheckResult {
  level: "error" | "warning";
  code: string;
  msg: string;
  task?: string;
  path: string;
  line: string;
}
