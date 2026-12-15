export interface NotificationSettings {
  previews: boolean;
}

interface NotificationSettingsOperation {
  parameters: { query?: never; header?: never; path?: never; cookie?: never };
  requestBody: { content: { "application/json": NotificationSettings } };
  responses: {
    200: {
      headers: Record<string, unknown>;
      content: { "application/json": NotificationSettings };
    };
    default: {
      headers: Record<string, unknown>;
      content: { "application/problem+json": unknown };
    };
  };
}

interface NotificationSettingsReadOperation {
  parameters: { query?: never; header?: never; path?: never; cookie?: never };
  requestBody?: never;
  responses: NotificationSettingsOperation["responses"];
}

export interface NotificationPaths {
  "/api/notifications/settings": {
    parameters: { query?: never; header?: never; path?: never; cookie?: never };
    get: NotificationSettingsReadOperation;
    put: NotificationSettingsOperation;
    post?: never;
    delete?: never;
    options?: never;
    head?: never;
    patch?: never;
    trace?: never;
  };
}
