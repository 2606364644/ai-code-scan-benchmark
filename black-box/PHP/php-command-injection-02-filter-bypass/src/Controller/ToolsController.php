<?php
namespace App\Controller;

use App\Service\InputFilterService;
use App\Service\ToolsService;

/**
 * Tools Controller with Input Filtering (INSUFFICIENT)
 */
class ToolsController
{
    private $filterService;
    private $toolsService;

    public function __construct()
    {
        $this->filterService = new InputFilterService();
        $this->toolsService = new ToolsService();
    }

    public function ping($host)
    {
        if (empty($host)) {
            return ['error' => 'Host is required'];
        }

        // INSUFFICIENT: Filter can be bypassed
        $filteredHost = $this->filterService->filterCommandInput($host);

        if ($filteredHost === false) {
            return ['error' => 'Invalid host - contains blocked characters'];
        }

        error_log("Ping filtered host: " . $filteredHost);

        // PROPAGATION: Filtered but still vulnerable
        return $this->toolsService->pingHost($filteredHost);
    }
}
