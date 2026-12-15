import createFetchClient from "openapi-fetch";
import createClient from "openapi-react-query";

import type { NotificationPaths } from "@/lib/api/notification-paths";
import type { paths } from "@/lib/api/schema.gen";

export const fetchClient = createFetchClient<paths & NotificationPaths>({
  credentials: "same-origin",
});

export const $api = createClient(fetchClient);
