declare module "*?worker&url" {
  const url: string;
  export default url;
}

declare module "worker-loader!*" {
  class UploadWorker extends Worker {
    constructor();
  }

  export = UploadWorker;
}
