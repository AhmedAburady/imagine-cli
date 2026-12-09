interface ImportMetaEnv {
  /** The release tag the site was built for (v1.5.0), set by the release
   * workflow; unset in development. */
  readonly VITE_IMAGINE_VERSION?: string;
}
