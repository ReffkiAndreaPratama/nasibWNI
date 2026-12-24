// Client-side face proctoring wrapper for @mediapipe/tasks-vision.
// Video frames and webcam streams are never sent to the backend.
export type ProctorViolationType =
  | "NO_FACE"
  | "MULTIPLE_FACES"
  | "TAB_SWITCHED"
  | "CAMERA_DENIED";
